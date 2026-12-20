package ingest

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/urlsafe"
)

const (
	enrichPerRun        = 25
	enrichMaxAttempts   = 4
	enrichLease         = 30 * time.Minute
	enrichTimeout       = 60 * time.Second
	openAIBase          = "https://api.openai.com/v1"
	openAIProvider      = "openai"
	errNoEnrichmentKey  = "Multimodal enrichment needs an OpenAI API key."
	errEnrichmentFailed = "Multimodal enrichment failed."
)

type element struct {
	id           uuid.UUID
	documentID   uuid.UUID
	collectionID uuid.UUID
	kind         string
	text         string
	caption      *string
	context      *string
	attempts     int
}

type summarizer struct {
	client      *http.Client
	root        string
	apiKey      string
	model       string
	temperature float64
	problem     string
}

func (w *Worker) enrichLoop(ctx context.Context) {
	for ctx.Err() == nil {
		woken := w.bell.wait()
		claimed, err := w.claimElements(ctx)
		if err != nil && ctx.Err() == nil {
			slog.Warn("ingest: couldn't claim elements to enrich", "error", err.Error())
		}
		if len(claimed) > 0 {
			w.enrich(ctx, claimed)
			continue
		}
		timer := time.NewTimer(pollEvery)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-woken:
		case <-timer.C:
		}
		timer.Stop()
	}
}

func (w *Worker) claimElements(ctx context.Context) ([]element, error) {
	rows, err := w.core.Store.WritePool().Query(ctx, `UPDATE document_elements e
SET enrichment_lease_until = now() + make_interval(secs => $1), enrichment_attempts = e.enrichment_attempts + 1,
    updated_at = $2
WHERE e.id IN (
    SELECT el.id FROM document_elements el
    JOIN documents d ON d.id = el.document_id
    WHERE el.enrichment_status = 'pending' AND el.enrichment_run_after <= now()
      AND (el.enrichment_lease_until IS NULL OR el.enrichment_lease_until < now())
      AND el.enrichment_attempts < $4 AND d.status = 'ready'
    ORDER BY el.enrichment_run_after, el.id
    LIMIT $3
    FOR UPDATE OF el SKIP LOCKED
)
RETURNING e.id, e.document_id, e.collection_id, e.kind, e.text, e.caption, e.surrounding_context,
    e.enrichment_attempts`, enrichLease.Seconds(), store.Now(), enrichPerRun, enrichMaxAttempts)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (element, error) {
		var e element
		err := row.Scan(&e.id, &e.documentID, &e.collectionID, &e.kind, &e.text, &e.caption, &e.context, &e.attempts)
		return e, err
	})
}

func (w *Worker) enrich(ctx context.Context, claimed []element) {
	model := w.core.Settings.String(ctx, settings.ChatModel)
	temperature := w.core.Settings.Float(ctx, settings.ChatTemperature)
	byCollection := map[uuid.UUID]*summarizer{}
	touched := map[hub.Topic]struct{}{}
	for _, e := range claimed {
		if ctx.Err() != nil {
			return
		}
		s, ok := byCollection[e.collectionID]
		if !ok {
			s = w.summarizerFor(ctx, e.collectionID, model, temperature)
			byCollection[e.collectionID] = s
		}
		touched[hub.TopicDocument(e.documentID)] = struct{}{}
		if s.problem != "" {
			w.enrichFailed(ctx, e, s.problem, true)
			continue
		}
		callCtx, cancel := context.WithTimeout(ctx, enrichTimeout)
		summary, err := summarize(callCtx, s.client, s.root, s.apiKey, s.model, s.temperature, enrichmentPrompt(e))
		cancel()
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Warn("ingest: enriching an element failed", "element_id", e.id.String(),
				"attempt", e.attempts, "error", err.Error())
			w.enrichFailed(ctx, e, publicEnrichmentError(err), false)
			continue
		}
		_, err = w.core.Store.WritePool().Exec(ctx, `UPDATE document_elements
SET summary = $2, enrichment_status = 'ready', enrichment_error = NULL, enrichment_lease_until = NULL, updated_at = $3
WHERE id = $1`, e.id, truncateRunes(redact(summary), maxSummaryChars), store.Now())
		if err != nil {
			slog.Warn("ingest: couldn't store an element summary", "element_id", e.id.String(), "error", err.Error())
		}
	}
	w.core.Live.Changed(hub.Sorted(touched)...)
}

func (w *Worker) enrichFailed(ctx context.Context, e element, message string, final bool) {
	if final || e.attempts >= enrichMaxAttempts {
		_, err := w.core.Store.WritePool().Exec(ctx, `UPDATE document_elements
SET enrichment_status = 'failed', enrichment_error = $2, enrichment_lease_until = NULL, updated_at = $3
WHERE id = $1`, e.id, sanitize(message), store.Now())
		if err != nil {
			slog.Warn("ingest: couldn't mark an element failed", "element_id", e.id.String(), "error", err.Error())
		}
		return
	}
	delay := math.Min(math.Pow(2, float64(e.attempts)), retryCeilingSeconds)
	_, err := w.core.Store.WritePool().Exec(ctx, `UPDATE document_elements
SET enrichment_lease_until = NULL, enrichment_run_after = now() + make_interval(secs => $2), enrichment_error = $3,
    updated_at = $4
WHERE id = $1`, e.id, delay, sanitize(message), store.Now())
	if err != nil {
		slog.Warn("ingest: couldn't reschedule an element", "element_id", e.id.String(), "error", err.Error())
	}
}

func (w *Worker) summarizerFor(ctx context.Context, collectionID uuid.UUID, model string, temperature float64) *summarizer {
	s := &summarizer{model: model, temperature: temperature}
	s.apiKey = w.enrichmentKey(ctx, collectionID)
	if s.apiKey == "" {
		s.problem = errNoEnrichmentKey
		return s
	}
	policy := urlsafe.Policy{
		Allowlist:    w.core.Settings.Strings(ctx, settings.AllowedChatBaseURLs),
		AllowPrivate: w.core.Settings.Bool(ctx, settings.AllowPrivateChatBaseURLs),
	}
	client, root, err := policy.Client(ctx, openAIBase, enrichTimeout)
	if err != nil {
		s.problem = "Chat provider URL was rejected by SSRF protection."
		return s
	}
	s.client, s.root = client, root
	return s
}

func (w *Worker) enrichmentKey(ctx context.Context, collectionID uuid.UUID) string {
	col, err := catalog.ByID(ctx, w.core.Store.Read(), collectionID)
	if err == nil {
		identity, err := catalog.EmbeddingFor(ctx, w.core, col)
		if err == nil && identity.Provider == openAIProvider && identity.APIKey != "" {
			return identity.APIKey
		}
	}
	if w.core.Settings.String(ctx, settings.ChatProvider) == openAIProvider {
		return w.core.Settings.Secret(ctx, settings.ChatAPIKey)
	}
	return ""
}

func publicEnrichmentError(err error) string {
	var chat *chatError
	if errors.As(err, &chat) {
		return chat.Error()
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "The chat provider didn't respond in time."
	}
	return errEnrichmentFailed
}
