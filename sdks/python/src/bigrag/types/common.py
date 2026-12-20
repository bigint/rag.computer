from __future__ import annotations

from typing import Literal, NotRequired, TypedDict

HealthLevel = Literal["ok", "degraded", "down"]


class StatusResponse(TypedDict):
    status: str
    message: str


class HealthResponse(TypedDict):
    status: str
    version: str


class ReadinessResponse(TypedDict):
    status: Literal["ok", "degraded"]
    version: str
    postgres: bool
    postgres_error: NotRequired[str]
    vector_store: bool
    vector_store_version: NotRequired[str]
    vector_store_error: NotRequired[str]
    docling: bool
    docling_error: NotRequired[str]
    embedding: bool | None
    embedding_source: NotRequired[str]
    embedding_error: NotRequired[str]


class QueueStatsResponse(TypedDict):
    queued: int
    completed: int
    failed: int
    pending: int
    processing: int
    retrying: int
    leased_processing: int
    stale_processing: int


class QueueHealth(TypedDict):
    status: HealthLevel
    reasons: list[str]


class WorkerStatsResponse(TypedDict):
    online: bool
    status: str
    workers: int
    heartbeat_at: str | None
    heartbeat_age_seconds: float | None


class OutboxStats(TypedDict):
    pending: int
    failed: int


class ConnectorJobStats(TypedDict):
    pending: int
    running: int
    failed: int


class DocumentStats(TypedDict):
    total: int
    ready: int
    pending: int
    processing: int
    failed: int
    total_chunks: int
    total_tokens: int
    total_size_bytes: int


class PlatformStatsResponse(TypedDict):
    status: HealthLevel
    collections: int
    documents: DocumentStats
    webhooks: int
    queue: QueueStatsResponse
    queue_health: QueueHealth
    workers: WorkerStatsResponse
    webhook_outbox: OutboxStats
    connector_jobs: ConnectorJobStats


class OverviewStatusResponse(TypedDict):
    platform: PlatformStatsResponse
    readiness: ReadinessResponse


class CollectionsStatusResponse(TypedDict):
    collections_total: int
    documents_total: int
    documents_ready: int
    documents_pending: int
    documents_processing: int
    documents_failed: int
    total_chunks: int
    total_tokens: int
    total_size_bytes: int
