export type HealthLevel = "ok" | "degraded" | "down";

export interface StatusResponse {
  status: string;
  message: string;
}

export interface HealthResponse {
  status: string;
  version: string;
}

export interface ReadinessResponse {
  status: "ok" | "degraded";
  version: string;
  postgres: boolean;
  postgres_error?: string;
  vector_store: boolean;
  vector_store_version?: string;
  vector_store_error?: string;
  docling: boolean;
  docling_error?: string;
  embedding: boolean | null;
  embedding_source?: string;
  embedding_error?: string;
}

export interface QueueStatsResponse {
  queued: number;
  completed: number;
  failed: number;
  pending: number;
  processing: number;
  retrying: number;
  leased_processing: number;
  stale_processing: number;
}

export interface QueueHealth {
  status: HealthLevel;
  reasons: string[];
}

export interface WorkerStatsResponse {
  online: boolean;
  status: string;
  workers: number;
  heartbeat_at: string | null;
  heartbeat_age_seconds: number | null;
}

export interface OutboxStats {
  pending: number;
  failed: number;
}

export interface ConnectorJobStats {
  pending: number;
  running: number;
  failed: number;
}

export interface DocumentStats {
  total: number;
  ready: number;
  pending: number;
  processing: number;
  failed: number;
  total_chunks: number;
  total_tokens: number;
  total_size_bytes: number;
}

export interface PlatformStatsResponse {
  status: HealthLevel;
  collections: number;
  documents: DocumentStats;
  webhooks: number;
  queue: QueueStatsResponse;
  queue_health: QueueHealth;
  workers: WorkerStatsResponse;
  webhook_outbox: OutboxStats;
  connector_jobs: ConnectorJobStats;
}

export interface OverviewStatusResponse {
  platform: PlatformStatsResponse;
  readiness: ReadinessResponse;
}

export interface CollectionsStatusResponse {
  collections_total: number;
  documents_total: number;
  documents_ready: number;
  documents_pending: number;
  documents_processing: number;
  documents_failed: number;
  total_chunks: number;
  total_tokens: number;
  total_size_bytes: number;
}

export interface PageOptions {
  limit?: number;
  offset?: number;
  cursor?: string;
  include_total?: boolean;
}
