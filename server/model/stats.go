package model

import (
	"slices"
	"time"
)

type DocumentStats struct {
	Total          int64 `json:"total"`
	Ready          int64 `json:"ready"`
	Pending        int64 `json:"pending"`
	Processing     int64 `json:"processing"`
	Failed         int64 `json:"failed"`
	TotalChunks    int64 `json:"total_chunks"`
	TotalTokens    int64 `json:"total_tokens"`
	TotalSizeBytes int64 `json:"total_size_bytes"`
}

type QueueStats struct {
	Queued           int64 `json:"queued"`
	Completed        int64 `json:"completed"`
	Failed           int64 `json:"failed"`
	Pending          int64 `json:"pending"`
	Processing       int64 `json:"processing"`
	Retrying         int64 `json:"retrying"`
	LeasedProcessing int64 `json:"leased_processing"`
	StaleProcessing  int64 `json:"stale_processing"`
}

type OutboxStats struct {
	Pending int64 `json:"pending"`
	Failed  int64 `json:"failed"`
}

type ConnectorJobStats struct {
	Pending int64 `json:"pending"`
	Running int64 `json:"running"`
	Failed  int64 `json:"failed"`
}

type HealthLevel string

const (
	HealthOK       HealthLevel = "ok"
	HealthDegraded HealthLevel = "degraded"
	HealthDown     HealthLevel = "down"
)

type QueueHealth struct {
	Status  HealthLevel `json:"status"`
	Reasons []string    `json:"reasons"`
}

type WorkerStats struct {
	Online              bool       `json:"online"`
	Status              string     `json:"status"`
	Workers             int        `json:"workers"`
	HeartbeatAt         *time.Time `json:"heartbeat_at"`
	HeartbeatAgeSeconds *int       `json:"heartbeat_age_seconds"`
}

type PlatformStats struct {
	Status        HealthLevel       `json:"status"`
	Collections   int64             `json:"collections"`
	Documents     DocumentStats     `json:"documents"`
	Webhooks      int64             `json:"webhooks"`
	Queue         QueueStats        `json:"queue"`
	QueueHealth   QueueHealth       `json:"queue_health"`
	Workers       WorkerStats       `json:"workers"`
	WebhookOutbox OutboxStats       `json:"webhook_outbox"`
	ConnectorJobs ConnectorJobStats `json:"connector_jobs"`
}

type OverviewStatus struct {
	Platform  PlatformStats `json:"platform"`
	Readiness Readiness     `json:"readiness"`
}

type CollectionsStatus struct {
	CollectionsTotal    int64 `json:"collections_total"`
	DocumentsTotal      int64 `json:"documents_total"`
	DocumentsReady      int64 `json:"documents_ready"`
	DocumentsPending    int64 `json:"documents_pending"`
	DocumentsProcessing int64 `json:"documents_processing"`
	DocumentsFailed     int64 `json:"documents_failed"`
	TotalChunks         int64 `json:"total_chunks"`
	TotalTokens         int64 `json:"total_tokens"`
	TotalSizeBytes      int64 `json:"total_size_bytes"`
}

type VectorStorageHealth struct {
	Status  string  `json:"status"`
	Error   *string `json:"error"`
	Version *string `json:"version"`
}

type VectorStorageCollection struct {
	Name        string      `json:"name"`
	Documents   int64       `json:"documents"`
	Chunks      int64       `json:"chunks"`
	Bytes       int64       `json:"bytes"`
	VectorRows  int64       `json:"vector_rows"`
	VectorBytes int64       `json:"vector_bytes"`
	VectorIndex VectorIndex `json:"vector_index"`
}

type VectorStorageTotals struct {
	Collections int64 `json:"collections"`
	Documents   int64 `json:"documents"`
	Chunks      int64 `json:"chunks"`
	Bytes       int64 `json:"bytes"`
	VectorRows  int64 `json:"vector_rows"`
	VectorBytes int64 `json:"vector_bytes"`
}

type VectorStorageOverview struct {
	Provider    string                    `json:"provider"`
	Health      VectorStorageHealth       `json:"health"`
	Collections []VectorStorageCollection `json:"collections"`
	Totals      VectorStorageTotals       `json:"totals"`
}

func statsDeclarations() []declaration {
	return slices.Concat([]declaration{
		typeOf(DocumentStats{}),
		typeOf(QueueStats{}),
		typeOf(OutboxStats{}),
		typeOf(ConnectorJobStats{}),
		enumOf(HealthOK, HealthDegraded, HealthDown),
		typeOf(QueueHealth{}),
		typeOf(WorkerStats{}),
		typeOf(PlatformStats{}),
		typeOf(OverviewStatus{}),
		typeOf(CollectionsStatus{}),
		typeOf(VectorStorageHealth{}),
		typeOf(VectorStorageCollection{}),
		typeOf(VectorStorageTotals{}),
		typeOf(VectorStorageOverview{}),
	}, usageDeclarations())
}
