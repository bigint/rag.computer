package webhooks

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/settings"
)

const (
	batchSize        = 25
	perWebhook       = 5
	pollWhenBusy     = time.Second
	pollWhenIdle     = 5 * time.Second
	recordTimeout    = 10 * time.Second
	failureLogPeriod = time.Minute
)

type claimed struct {
	id        uuid.UUID
	webhookID uuid.UUID
	event     string
	payload   string
	attempt   int
	url       string
	sealed    []byte
}

func (s *Service) Run(ctx context.Context) {
	wake, err := s.core.Store.Listen(ctx, Channel)
	if err != nil {
		slog.Warn("webhooks: couldn't listen for deliveries; polling instead", "error", err.Error())
	}
	var lastWarned time.Time
	for {
		found, err := s.drain(ctx)
		if ctx.Err() != nil {
			return
		}
		if err != nil && time.Since(lastWarned) > failureLogPeriod {
			slog.Warn("webhooks: couldn't deliver the outbox", "error", err.Error())
			lastWarned = time.Now()
		}
		wait := pollWhenIdle
		if found > 0 {
			wait = pollWhenBusy
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case _, open := <-wake:
			if !open {
				wake = nil
			}
		case <-timer.C:
		}
		timer.Stop()
	}
}

func (s *Service) drain(ctx context.Context) (int, error) {
	rules := schedule{delays: s.core.Settings.Ints(ctx, settings.WebhookRetryDelays)}
	batch, err := s.claim(ctx, claimFor(s.timeout(ctx)))
	if err != nil || len(batch) == 0 {
		return 0, err
	}
	var wg sync.WaitGroup
	for _, item := range batch {
		wg.Go(func() { s.attempt(ctx, item, rules) })
	}
	wg.Wait()
	s.core.Live.Changed(hub.TopicWebhooks)
	return len(batch), nil
}

func (s *Service) claim(ctx context.Context, lease time.Duration) ([]claimed, error) {
	now := time.Now().UTC()
	rows, err := s.core.Store.WritePool().Query(ctx,
		`WITH due AS (
             SELECT id FROM webhook_deliveries
             WHERE status = 'pending' AND (next_retry_at IS NULL OR next_retry_at <= $1)
             ORDER BY created_at, id
             LIMIT $3
             FOR UPDATE SKIP LOCKED
         )
         UPDATE webhook_deliveries d
         SET attempts = d.attempts + 1, next_retry_at = $2
         FROM due, webhooks w
         WHERE d.id = due.id AND w.id = d.webhook_id
         RETURNING d.id, d.webhook_id, d.event, d.payload::text, d.attempts, w.url, w.secret_sealed`,
		now, now.Add(lease), batchSize)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (claimed, error) {
		var c claimed
		err := row.Scan(&c.id, &c.webhookID, &c.event, &c.payload, &c.attempt, &c.url, &c.sealed)
		return c, err
	})
}

func (s *Service) gate(id uuid.UUID) chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.gates[id]
	if !ok {
		g = make(chan struct{}, perWebhook)
		s.gates[id] = g
	}
	return g
}

func (s *Service) attempt(ctx context.Context, item claimed, rules schedule) {
	var out outcome
	secret, err := s.OpenSecret(item.webhookID, item.sealed)
	if err != nil {
		out = failed(nil, "The webhook secret couldn't be opened.", true)
	} else {
		g := s.gate(item.webhookID)
		select {
		case g <- struct{}{}:
		case <-ctx.Done():
			return
		}
		out = s.post(ctx, item.url, secret, item.event, item.id.String(), []byte(item.payload))
		<-g
	}
	if ctx.Err() != nil {
		return
	}
	s.record(item, out, rules)
}

func (s *Service) record(item claimed, out outcome, rules schedule) {
	ctx, cancel := context.WithTimeout(context.Background(), recordTimeout)
	defer cancel()
	now := time.Now().UTC()
	delivered := out.result.Status == model.DeliveryDelivered
	var err error
	switch {
	case delivered:
		_, err = s.core.Store.WritePool().Exec(ctx,
			`UPDATE webhook_deliveries SET status = 'delivered', last_status_code = $2, last_error = NULL,
                    next_retry_at = NULL, completed_at = $3
             WHERE id = $1`, item.id, out.result.StatusCode, now)
	case out.terminal || rules.exhausted(item.attempt):
		_, err = s.core.Store.WritePool().Exec(ctx,
			`UPDATE webhook_deliveries SET status = 'failed', last_status_code = $2, last_error = $3,
                    next_retry_at = NULL, completed_at = $4
             WHERE id = $1`, item.id, out.result.StatusCode, out.result.Error, now)
		slog.Error("webhooks: delivery failed for good", "webhook", item.webhookID, "delivery", item.id,
			"event", item.event, "error", deref(out.result.Error))
	default:
		retryIn := rules.after(item.attempt, jitter)
		_, err = s.core.Store.WritePool().Exec(ctx,
			`UPDATE webhook_deliveries SET last_status_code = $2, last_error = $3, next_retry_at = $4
             WHERE id = $1`, item.id, out.result.StatusCode, out.result.Error, now.Add(retryIn))
		slog.Warn("webhooks: delivery failed; retrying", "webhook", item.webhookID, "delivery", item.id,
			"event", item.event, "attempt", item.attempt, "error", deref(out.result.Error),
			"retry_in", retryIn.Round(time.Second).String())
	}
	if err != nil {
		slog.Warn("webhooks: couldn't record a delivery", "delivery", item.id, "error", err.Error())
	}
}

func deref(text *string) string {
	if text == nil {
		return ""
	}
	return *text
}
