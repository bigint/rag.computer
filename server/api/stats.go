package api

import (
	"context"
	"net/http"

	"github.com/bigint/rag.computer/server/accesslog"
	"github.com/bigint/rag.computer/server/embed"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
)

const (
	statsDefaultAccessWindow = 7
	statsMaxAccessWindow     = 90
)

func (s *AppState) statsRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "GET /v1/stats", Handler: s.handlePlatformStats},
		{Pattern: "GET /v1/status/overview", Handler: s.handleOverviewStatus},
		{Pattern: "GET /v1/status/collections", Handler: s.handleCollectionsStatus},
		{Pattern: "GET /v1/status/usage", Handler: s.handleStatsUsage},
		{Pattern: "GET /v1/usage", Handler: s.handleStatsUsage},
		{Pattern: "GET /v1/embeddings/models", Handler: s.handleEmbeddingModels},
		{Pattern: "GET /v1/admin/vector-storage/overview", Handler: s.handleVectorStorageOverview},
		{Pattern: "GET /v1/admin/status/access", Handler: s.handleAccessStatus},
	}
}

func (s *AppState) handlePlatformStats(w http.ResponseWriter, r *http.Request) error {
	p, err := signedIn(r)
	if err != nil {
		return err
	}
	if err := forbidPinned(p); err != nil {
		return err
	}
	stats, err := s.statsPlatform(r.Context())
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, stats)
}

func (s *AppState) handleOverviewStatus(w http.ResponseWriter, r *http.Request) error {
	p, err := requireScope(r, "collection:read")
	if err != nil {
		return err
	}
	if err := forbidPinned(p); err != nil {
		return err
	}
	ctx := r.Context()
	stats, err := s.statsPlatform(ctx)
	if err != nil {
		return err
	}
	readiness, _ := s.readiness(ctx)
	return httpapi.WriteJSON(w, http.StatusOK, model.OverviewStatus{Platform: stats, Readiness: readiness})
}

func (s *AppState) handleCollectionsStatus(w http.ResponseWriter, r *http.Request) error {
	p, err := requireScope(r, "collection:read")
	if err != nil {
		return err
	}
	if err := forbidPinned(p); err != nil {
		return err
	}
	ctx := r.Context()
	var out model.CollectionsStatus
	var docs model.DocumentStats
	err = s.Core.Store.Read().QueryRow(ctx, "SELECT count(*) FROM collections").Scan(&out.CollectionsTotal)
	if err != nil {
		return err
	}
	if docs, err = s.statsDocuments(ctx); err != nil {
		return err
	}
	out.DocumentsTotal = docs.Total
	out.DocumentsReady = docs.Ready
	out.DocumentsPending = docs.Pending
	out.DocumentsProcessing = docs.Processing
	out.DocumentsFailed = docs.Failed
	out.TotalChunks = docs.TotalChunks
	out.TotalTokens = docs.TotalTokens
	out.TotalSizeBytes = docs.TotalSizeBytes
	return httpapi.WriteJSON(w, http.StatusOK, out)
}

func (s *AppState) handleAccessStatus(w http.ResponseWriter, r *http.Request) error {
	if _, err := admin(r); err != nil {
		return err
	}
	days, ok := httpapi.QueryInt(r.URL.Query(), "window_days", statsDefaultAccessWindow)
	if !ok || days < 1 || days > statsMaxAccessWindow {
		return form.Invalid("window_days", "must be a whole number from 1 to 90")
	}
	overview, err := accesslog.Overview(r.Context(), s.Core.Store.Read(), days)
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, overview)
}

func (s *AppState) handleEmbeddingModels(w http.ResponseWriter, r *http.Request) error {
	p, err := signedIn(r)
	if err != nil {
		return err
	}
	if err := forbidPinned(p); err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, model.EmbeddingModelList{Models: embed.Models()})
}

func (s *AppState) statsDocuments(ctx context.Context) (model.DocumentStats, error) {
	var d model.DocumentStats
	err := s.Core.Store.Read().QueryRow(ctx,
		`SELECT count(*), count(*) FILTER (WHERE status = 'ready'), count(*) FILTER (WHERE status = 'pending'),
                count(*) FILTER (WHERE status = 'processing'), count(*) FILTER (WHERE status = 'failed'),
                COALESCE(sum(chunk_count), 0)::bigint, COALESCE(sum(token_count), 0)::bigint,
                COALESCE(sum(file_size), 0)::bigint
         FROM documents`).
		Scan(&d.Total, &d.Ready, &d.Pending, &d.Processing, &d.Failed, &d.TotalChunks, &d.TotalTokens, &d.TotalSizeBytes)
	return d, err
}

func (s *AppState) statsPlatform(ctx context.Context) (model.PlatformStats, error) {
	out := model.PlatformStats{}
	db := s.Core.Store.Read()
	err := db.QueryRow(ctx, "SELECT (SELECT count(*) FROM collections), (SELECT count(*) FROM webhooks)").
		Scan(&out.Collections, &out.Webhooks)
	if err != nil {
		return out, err
	}
	if out.Documents, err = s.statsDocuments(ctx); err != nil {
		return out, err
	}
	q := &out.Queue
	err = db.QueryRow(ctx,
		`SELECT count(*) FILTER (WHERE status = 'pending'),
                count(*) FILTER (WHERE status = 'pending' AND attempts > 0),
                count(*) FILTER (WHERE status = 'processing'),
                count(*) FILTER (WHERE status = 'processing' AND lease_until > now()),
                count(*) FILTER (WHERE status = 'processing' AND (lease_until IS NULL OR lease_until <= now())),
                count(*) FILTER (WHERE status = 'ready'),
                count(*) FILTER (WHERE status = 'failed')
         FROM documents`).
		Scan(&q.Pending, &q.Retrying, &q.Processing, &q.LeasedProcessing, &q.StaleProcessing, &q.Completed, &q.Failed)
	if err != nil {
		return out, err
	}
	q.Queued = q.Pending
	err = db.QueryRow(ctx,
		`SELECT (SELECT count(*) FROM webhook_deliveries WHERE status = 'pending'),
                (SELECT count(*) FROM webhook_deliveries WHERE status = 'failed'),
                (SELECT count(*) FROM connector_sync_jobs WHERE status = 'pending'),
                (SELECT count(*) FROM connector_sync_jobs WHERE status = 'running'),
                (SELECT count(*) FROM connector_sync_jobs WHERE status = 'failed')`).
		Scan(&out.WebhookOutbox.Pending, &out.WebhookOutbox.Failed,
			&out.ConnectorJobs.Pending, &out.ConnectorJobs.Running, &out.ConnectorJobs.Failed)
	if err != nil {
		return out, err
	}
	workers := s.Core.Config.Workers
	out.Workers = model.WorkerStats{Online: workers > 0, Status: "offline", Workers: workers}
	if out.Workers.Online {
		out.Workers.Status = "online"
	}
	out.QueueHealth = statsQueueHealth(out.Queue, out.Workers.Online)
	out.Status = out.QueueHealth.Status
	return out, nil
}

func statsQueueHealth(q model.QueueStats, workerOnline bool) model.QueueHealth {
	reasons := []string{}
	active := q.Pending + q.Processing
	switch {
	case !workerOnline && active > 0:
		reasons = append(reasons, "worker_offline_with_active_queue")
	case !workerOnline:
		reasons = append(reasons, "worker_offline")
	}
	if q.StaleProcessing > 0 {
		reasons = append(reasons, "stale_processing_jobs")
	}
	if q.Retrying > 0 {
		reasons = append(reasons, "retrying_jobs")
	}
	status := model.HealthOK
	switch {
	case len(reasons) > 0 && reasons[0] == "worker_offline_with_active_queue":
		status = model.HealthDown
	case len(reasons) > 0:
		status = model.HealthDegraded
	}
	return model.QueueHealth{Status: status, Reasons: reasons}
}
