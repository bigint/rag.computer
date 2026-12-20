// Made by `bigrag types`; do not edit.

export type APIKey = { id: string, name: string, prefix: string, active: boolean, scopes: Array<string>, collection: string | null, tenant: string | null, last_used_at: string | null, expires_at: string | null, created_at: string, updated_at: string, };

export type APIKeyList = { keys: Array<APIKey>, total: number | null, next_cursor: string | null, };

export type AccessLogBucket = { label: string, count: number, avg_latency_ms: number | null, };

export type AccessLogEntry = { id: string, actor_id: string | null, actor_email: string | null, api_key_id: string | null, api_key_name: string | null, auth_method: string | null, action: string, resource_type: string, resource_id: string | null, collection_name: string | null, method: string, path: string, route: string | null, status_code: number, success: boolean, latency_ms: number, request_id: string | null, metadata: { [key in string]: JsonValue }, ip: string | null, user_agent: string | null, created_at: string, };

export type AccessLogList = { entries: Array<AccessLogEntry>, total: number | null, next_cursor: string | null, };

export type AccessLogOverview = { window_days: number, total_events: number, success_rate: number, error_rate: number, avg_latency_ms: number, p95_latency_ms: number, unique_users: number, query_events: number, by_action: Array<AccessLogBucket>, latency_by_action: Array<AccessLogBucket>, timeline: Array<AccessLogTimelinePoint>, recent: Array<AccessLogEntry>, };

export type AccessLogTimelinePoint = { bucket: string, events: number, errors: number, avg_latency_ms: number, };

export type Analytics = { collection: string, period_24h: PeriodStats, period_7d: PeriodStats, period_30d: PeriodStats, top_queries: Array<TopQuery>, };

export type AuditLogEntry = { id: string, actor_id: string | null, actor_email: string | null, api_key_id: string | null, action: string, resource_type: string, resource_id: string | null, metadata: { [key in string]: JsonValue }, ip: string | null, user_agent: string | null, created_at: string, };

export type AuditLogList = { entries: Array<AuditLogEntry>, total: number | null, next_cursor: string | null, };

export type AuthMethod = "session" | "api_key";

export type BatchQueryItem = { collection: string, query: string, top_k?: number, filters?: { [key in string]: JsonValue }, min_score?: number, search_mode?: SearchMode, rerank?: boolean, multimodal?: boolean, skip_cache?: boolean, };

export type BatchQueryRequest = { queries: Array<BatchQueryItem>, };

export type BatchQueryResponse = { results: Array<QueryResponse>, };

export type ChatCreateRequest = { message: string, collection: string, stream?: boolean, model_provider?: ChatProvider, model?: string, temperature?: number, top_k?: number, search_mode?: SearchMode, min_score?: number, rerank?: boolean, filters?: { [key in string]: JsonValue }, multimodal?: boolean, system_prompt?: string, provider_api_key?: string, provider_base_url?: string, };

export type ChatCreateResponse = { message: ChatMessage, assistant_message: ChatMessage, sources: Array<ChatSource>, timings: QueryTimings | null, };

export type ChatDeltaEvent = { delta: string, };

export type ChatElementRef = { document_id: string | null, element_index: number, kind: string, text: string, summary: string | null, caption: string | null, asset_path: string | null, page_no: number | null, bbox: JsonValue, metadata: { [key in string]: JsonValue }, };

export type ChatErrorEvent = { error: string, };

export type ChatMessage = { id: string, role: ChatRole, content: string, status: ChatMessageStatus, error_message: string | null, model_provider: string | null, model: string | null, retrieval: { [key in string]: JsonValue }, sources: Array<ChatSource>, created_at: string, };

export type ChatMessageStatus = "complete" | "error";

export type ChatProvider = "openai" | "openai_compatible";

export type ChatQuestionSuggestionsRequest = { collection: string, model?: string, temperature?: number, };

export type ChatQuestionSuggestionsResponse = { collection: string, questions: Array<string>, generated_at: string | null, model: string | null, };

export type ChatRole = "user" | "assistant" | "system";

export type ChatSource = { id: string, text: string, score: number, document_id: string | null, document_filename: string | null, chunk_index: number | null, page_no: number | null, char_start: number | null, char_end: number | null, multimodal_elements: Array<ChatElementRef>, metadata: { [key in string]: JsonValue }, };

export type ChatSourcesEvent = { collection: string, sources: Array<ChatSource>, timings: QueryTimings, };

export type ChunkStrategy = "paragraph" | "recursive";

export type Collection = { id: string, name: string, description: string, embedding_provider: EmbeddingProvider, embedding_model: string, dimension: number, chunk_size: number, chunk_overlap: number, chunk_strategy: ChunkStrategy, tenant_field: string | null, has_metadata_schema: boolean, document_count: number, has_api_key: boolean, embedding_preset_id: string | null, reranking_enabled: boolean, reranking_model: string, has_reranking_api_key: boolean, multimodal_enabled: boolean, multimodal_enrichment_enabled: boolean, default_top_k: number, default_min_score: number | null, default_search_mode: SearchMode, vector_index: VectorIndex, metadata: { [key in string]: JsonValue }, created_at: string, updated_at: string, };

export type CollectionInput = { name: string, description?: string, embedding_preset_id?: string | null, embedding_provider?: EmbeddingProvider | null, embedding_model?: string | null, embedding_api_key?: string | null, embedding_base_url?: string | null, dimension?: number | null, chunk_size?: number, chunk_overlap?: number, chunk_strategy?: ChunkStrategy, tenant_field?: string | null, metadata_schema?: { [key in string]: JsonValue }, metadata?: { [key in string]: JsonValue }, reranking_enabled?: boolean, reranking_model?: string, reranking_api_key?: string | null, multimodal_enabled?: boolean, multimodal_enrichment_enabled?: boolean, default_top_k?: number, default_min_score?: number | null, default_search_mode?: SearchMode, };

export type CollectionList = { collections: Array<Collection>, total: number | null, next_cursor: string | null, };

export type CollectionStats = { collection: string, document_count: number, total_chunks: number, total_tokens: number, total_size_bytes: number, status_counts: { [key in string]: number }, vectors: VectorTableStats, };

export type CollectionUpdate = { description?: string | null, metadata?: { [key in string]: JsonValue }, embedding_api_key?: string | null, reranking_enabled?: boolean | null, reranking_model?: string | null, reranking_api_key?: string | null, multimodal_enabled?: boolean | null, multimodal_enrichment_enabled?: boolean | null, default_top_k?: number | null, default_min_score?: number | null, default_search_mode?: SearchMode | null, chunk_strategy?: ChunkStrategy | null, metadata_schema?: { [key in string]: JsonValue }, };

export type CollectionUsage = { collection: string, documents: number, chunks: number, storage_bytes: number, embedding_tokens: number, embedding_cost_usd_estimate: number, queries: number, avg_latency_ms: number, };

export type CollectionsStatus = { collections_total: number, documents_total: number, documents_ready: number, documents_pending: number, documents_processing: number, documents_failed: number, total_chunks: number, total_tokens: number, total_size_bytes: number, };

export type ConnectorJobStats = { pending: number, running: number, failed: number, };

export type ConnectorProvider = "s3";

export type ConnectorSource = { id: string, provider: ConnectorProvider, collection_name: string, bucket: string, prefix: string, region: string, endpoint_url: string | null, force_path_style: boolean, has_credentials: boolean, root_id: string, root_name: string, source_type: ConnectorSourceType, status: ConnectorSourceStatus, schedule_enabled: boolean, sync_interval_hours: number, last_sync_at: string | null, next_sync_at: string | null, last_error: string | null, metadata: { [key in string]: JsonValue }, created_at: string, updated_at: string, };

export type ConnectorSourceInput = { collection_name: string, bucket: string, prefix?: string, region?: string | null, endpoint_url?: string | null, force_path_style?: boolean, access_key_id: string, secret_access_key: string, session_token?: string | null, schedule_enabled?: boolean, sync_interval_hours?: number, metadata?: { [key in string]: JsonValue }, };

export type ConnectorSourceList = { sources: Array<ConnectorSource>, total: number, };

export type ConnectorSourceStatus = "idle" | "syncing" | "error";

export type ConnectorSourceType = "prefix";

export type ConnectorSourceUpdate = { bucket?: string, prefix?: string, region?: string | null, endpoint_url?: string | null, force_path_style?: boolean, access_key_id?: string, secret_access_key?: string, session_token?: string | null, schedule_enabled?: boolean, sync_interval_hours?: number, metadata?: { [key in string]: JsonValue }, };

export type ConnectorSyncJob = { id: string, provider: ConnectorProvider, source_id: string | null, trigger: ConnectorSyncTrigger, status: ConnectorSyncStatus, total_found: number, total_created: number, total_updated: number, total_skipped: number, total_deleted: number, total_failed: number, error_message: string | null, details: { [key in string]: JsonValue }, started_at: string | null, completed_at: string | null, created_at: string, updated_at: string, };

export type ConnectorSyncJobList = { jobs: Array<ConnectorSyncJob>, total: number, };

export type ConnectorSyncStatus = "pending" | "running" | "complete" | "failed";

export type ConnectorSyncTrigger = "initial" | "manual" | "scheduled";

export type CreateAPIKeyInput = { name: string, expires_at?: string, scopes?: Array<string>, collection?: string, tenant?: string, };

export type CreateMCPServerInput = { title: string, server_name: string, collection?: string, };

export type CreateUserInput = { email: string, password: string, display_name?: string, role?: Role, };

export type Created = { id: string, };

export type CreatedAPIKey = { key: string, id: string, name: string, prefix: string, active: boolean, scopes: Array<string>, collection: string | null, tenant: string | null, last_used_at: string | null, expires_at: string | null, created_at: string, updated_at: string, };

export type CreatedMCPServer = { api_key: string, id: string, title: string, server_name: string, collection: string | null, key_prefix: string, last_used_at: string | null, created_at: string, updated_at: string, };

export type CreatedWebhook = { secret: string, id: string, url: string, events: Array<string>, collections: Array<string> | null, active: boolean, created_by: string | null, created_at: string, updated_at: string, };

export type CredentialCheck = { ok: boolean, code?: string, message?: string, };

export type Document = { id: string, collection_id: string, filename: string, file_type: string, file_size: number, chunk_count: number, multimodal_element_count: number, status: DocumentStatus, error_message: string | null, metadata: { [key in string]: JsonValue }, content_hash: string | null, deduped: boolean, progress: DocumentProgress, created_at: string, updated_at: string, };

export type DocumentBatch = { documents: Array<Document>, total: number, };

export type DocumentBatchDelete = { status: string, deleted: number, errors: Array<DocumentBatchError>, };

export type DocumentBatchError = { document_id: string, error: string, };

export type DocumentBatchReprocess = { status: string, queued: number, errors: Array<DocumentBatchError>, };

export type DocumentChunk = { id: string, document_id: string | null, text: string, chunk_index: number, metadata: { [key in string]: JsonValue }, };

export type DocumentChunkList = { chunks: Array<DocumentChunk>, total: number, };

export type DocumentElement = { id: string, document_id: string, collection_id: string, element_index: number, kind: string, text: string, summary: string | null, caption: string | null, asset_path: string | null, page_no: number | null, bbox: JsonValue, char_start: number | null, char_end: number | null, surrounding_context: string | null, metadata: { [key in string]: JsonValue }, enrichment_status: string, enrichment_error: string | null, created_at: string, updated_at: string, };

export type DocumentElementList = { elements: Array<DocumentElement>, total: number, };

export type DocumentIDs = { document_ids: Array<string>, };

export type DocumentList = { documents: Array<Document>, total: number | null, next_cursor: string | null, };

export type DocumentProgress = { document_id: string, collection_name: string, step: string, status: string, message: string, progress: number, detail: { [key in string]: JsonValue }, };

export type DocumentStats = { total: number, ready: number, pending: number, processing: number, failed: number, total_chunks: number, total_tokens: number, total_size_bytes: number, };

export type DocumentStatus = "pending" | "processing" | "ready" | "failed";

export type DocumentStatusItem = { id: string, status: DocumentStatus, error_message: string | null, chunk_count: number, multimodal_element_count: number, progress: DocumentProgress, };

export type DocumentStatusList = { documents: Array<DocumentStatusItem>, total: number, };

export type EmbeddingCredentialsInput = { provider: EmbeddingProvider, model: string, api_key: string, base_url?: string | null, };

export type EmbeddingModel = { provider: EmbeddingProvider, model: string, dimension: number, description: string, };

export type EmbeddingModelList = { models: Array<EmbeddingModel>, };

export type EmbeddingPreset = { id: string, name: string, provider: EmbeddingProvider, model: string, base_url: string | null, dimension: number, has_api_key: boolean, created_at: string, updated_at: string, };

export type EmbeddingPresetInput = { name?: string, provider?: EmbeddingProvider, model?: string, api_key?: string, base_url?: string | null, dimension?: number, };

export type EmbeddingPresetList = { presets: Array<EmbeddingPreset>, total: number, };

export type EmbeddingProvider = "openai" | "openai_compatible" | "cohere" | "voyage";

export type EvaluationCase = { query: string, relevant_ids: Array<string>, top_k?: number, filters?: { [key in string]: JsonValue }, };

export type EvaluationCaseResult = { query: string, hit_ids: Array<string>, expected_ids: Array<string>, recall_at_k: number, reciprocal_rank: number, ndcg_at_k: number, };

export type EvaluationRequest = { collection: string, cases: Array<EvaluationCase>, top_k: number, search_mode?: SearchMode, filters?: { [key in string]: JsonValue }, };

export type EvaluationResponse = { collection: string, total_cases: number, recall_at_k_avg: number, mrr: number, ndcg_at_k_avg: number, per_case: Array<EvaluationCaseResult>, };

export type GlobalDocument = { collection_name: string, id: string, collection_id: string, filename: string, file_type: string, file_size: number, chunk_count: number, multimodal_element_count: number, status: DocumentStatus, error_message: string | null, metadata: { [key in string]: JsonValue }, content_hash: string | null, deduped: boolean, progress: DocumentProgress, created_at: string, updated_at: string, };

export type GlobalDocumentList = { documents: Array<GlobalDocument>, total: number | null, next_cursor: string | null, };

export type Health = { status: string, version: string, };

export type HealthLevel = "ok" | "degraded" | "down";

export type JsonValue = number | string | boolean | Array<JsonValue> | { [key in string]: JsonValue } | null;

export type LoginInput = { email: string, password: string, };

export type MCPServer = { id: string, title: string, server_name: string, collection: string | null, key_prefix: string, last_used_at: string | null, created_at: string, updated_at: string, };

export type MCPServerList = { servers: Array<MCPServer>, total: number, };

export type Me = { user: User, };

export type MultiQueryRequest = { collections: Array<string>, query: string, top_k?: number, filters?: { [key in string]: JsonValue }, min_score?: number, search_mode?: SearchMode, rerank?: boolean, multimodal?: boolean, skip_cache?: boolean, };

export type MultiQueryResponse = { results: Array<QueryResult>, query: string, collections: Array<string>, total: number, };

export type MultimodalElementRef = { id: string, kind: string, page_no: number | null, text: string, summary: string | null, asset_url: string | null, };

export type OutboxStats = { pending: number, failed: number, };

export type OverviewStatus = { platform: PlatformStats, readiness: Readiness, };

export type PasswordInput = { current_password: string, new_password: string, };

export type PeriodStats = { query_count: number, avg_latency_ms: number, avg_score: number, avg_result_count: number, };

export type PlatformStats = { status: HealthLevel, collections: number, documents: DocumentStats, webhooks: number, queue: QueueStats, queue_health: QueueHealth, workers: WorkerStats, webhook_outbox: OutboxStats, connector_jobs: ConnectorJobStats, };

export type Preferences = { data: { [key in string]: JsonValue }, };

export type QueryRequest = { query: string, top_k?: number, filters?: { [key in string]: JsonValue }, min_score?: number, search_mode?: SearchMode, rerank?: boolean, multimodal?: boolean, skip_cache?: boolean, };

export type QueryResponse = { results: Array<QueryResult>, query: string, collection: string, total: number, timings?: QueryTimings, };

export type QueryResult = { id: string, text: string, score: number, document_id: string | null, document_filename: string | null, chunk_index: number, page_no: number | null, char_start: number | null, char_end: number | null, multimodal_elements: Array<MultimodalElementRef>, metadata: { [key in string]: JsonValue }, collection?: string, };

export type QueryTimings = { embed_ms: number, search_ms: number, rerank_ms: number, cache_ms: number, total_ms: number, cache_hit: boolean, };

export type QueueHealth = { status: HealthLevel, reasons: Array<string>, };

export type QueueStats = { queued: number, completed: number, failed: number, pending: number, processing: number, retrying: number, leased_processing: number, stale_processing: number, };

export type Readiness = { status: ReadinessStatus, version: string, postgres: boolean, postgres_error?: string, vector_store: boolean, vector_store_version?: string, vector_store_error?: string, docling: boolean, docling_error?: string, embedding: boolean | null, embedding_source?: string, embedding_error?: string, };

export type ReadinessStatus = "ok" | "degraded";

export type Role = "admin" | "member";

export type SearchMode = "semantic" | "keyword" | "hybrid";

export type SettingGroup = "security" | "ingestion" | "queue" | "search" | "chat" | "webhooks" | "retention";

export type SettingKind = "bool" | "int" | "float" | "string" | "string_list" | "int_list" | "select" | "secret";

export type SettingSource = "database" | "bootstrap" | "default";

export type SettingSpec = { key: string, group: SettingGroup, label: string, description: string, kind: SettingKind, default: JsonValue, options: Array<string>, min: number | null, max: number | null, secret: boolean, };

export type SettingValue = { key: string, value: JsonValue, has_value: boolean, source: SettingSource, updated_at: string | null, updated_by: string | null, };

export type SettingsList = { specs: Array<SettingSpec>, values: { [key in string]: SettingValue }, };

export type SettingsReset = { keys: Array<string>, };

export type SettingsTestResult = { status: string, checked: Array<string>, message: string, };

export type SettingsUpdate = { values: { [key in string]: JsonValue }, };

export type SetupInput = { setup_code: string, email: string, password: string, display_name: string, };

export type SetupStatus = { needs_setup: boolean, version: string, };

export type Status = { status: string, message: string, };

export type TopQuery = { query: string, count: number, };

export type UpdateAPIKeyInput = { name?: string, active?: boolean, expires_at?: string, scopes?: Array<string>, collection?: string, tenant?: string, };

export type UpdateMCPServerInput = { title?: string, server_name?: string, collection?: string, };

export type UpdateUserInput = { email?: string, display_name?: string, role?: Role, password?: string, };

export type UploadSession = { id: string, collection_id: string, collection_name: string, status: string, total_files: number, total_bytes: number, uploaded_files: number, queued_files: number, processing_files: number, completed_files: number, failed_files: number, canceled_files: number, active_files: number, recent_items: Array<UploadSessionItem>, metadata: { [key in string]: JsonValue }, created_at: string, updated_at: string, closed_at: string | null, };

export type UploadSessionFile = { item: UploadSessionItem, session: UploadSession, };

export type UploadSessionInput = { total_files: number, total_bytes: number, metadata?: { [key in string]: JsonValue }, };

export type UploadSessionItem = { id: string, client_item_id: string, document_id: string | null, filename: string, file_type: string, file_size: number, content_hash: string | null, status: string, document_status: DocumentStatus | null, error_message: string | null, created_at: string, updated_at: string, };

export type Usage = { window_days: number, queries_total: number, queries_per_day_avg: number, documents_total: number, chunks_total: number, storage_bytes_total: number, embedding_tokens_total: number, embedding_cost_usd_estimate: number, avg_latency_ms: number, timeline: Array<UsageDay>, by_collection: Array<CollectionUsage>, };

export type UsageDay = { date: string, queries: number, avg_latency_ms: number, };

export type User = { id: string, email: string, display_name: string, role: Role, last_login_at: string | null, created_at: string, updated_at: string, };

export type UserList = { users: Array<User>, total: number | null, next_cursor: string | null, };

export type VectorDeleteRequest = { ids?: Array<string>, filter?: { [key in string]: JsonValue }, };

export type VectorDeleteResponse = { status: string, deleted: number, };

export type VectorEntry = { id: string, embedding: Array<number>, text?: string, metadata?: { [key in string]: JsonValue }, };

export type VectorFetchRequest = { ids: Array<string>, };

export type VectorFetchResponse = { vectors: Array<VectorRecord>, };

export type VectorIndex = "hnsw" | "exact";

export type VectorRecord = { id: string, document_id: string | null, chunk_index: number, text: string, metadata: { [key in string]: JsonValue }, embedding: Array<number>, };

export type VectorStorageCollection = { name: string, documents: number, chunks: number, bytes: number, vector_rows: number, vector_bytes: number, vector_index: VectorIndex, };

export type VectorStorageHealth = { status: string, error: string | null, version: string | null, };

export type VectorStorageOverview = { provider: string, health: VectorStorageHealth, collections: Array<VectorStorageCollection>, totals: VectorStorageTotals, };

export type VectorStorageTotals = { collections: number, documents: number, chunks: number, bytes: number, vector_rows: number, vector_bytes: number, };

export type VectorTableStats = { rows: number, table_bytes: number, index: VectorIndex, };

export type VectorUpsertRequest = { vectors: Array<VectorEntry>, };

export type VectorUpsertResponse = { status: string, upserted: number, };

export type Webhook = { id: string, url: string, events: Array<string>, collections: Array<string> | null, active: boolean, created_by: string | null, created_at: string, updated_at: string, };

export type WebhookDelivery = { id: string, webhook_id: string, event: string, payload: { [key in string]: JsonValue }, status: WebhookDeliveryStatus, attempts: number, last_status_code: number | null, last_error: string | null, created_at: string, completed_at: string | null, };

export type WebhookDeliveryList = { deliveries: Array<WebhookDelivery>, total: number | null, next_cursor: string | null, };

export type WebhookDeliveryStatus = "pending" | "delivered" | "failed";

export type WebhookEvent = "collection.created" | "collection.updated" | "collection.deleted" | "collection.truncated" | "connector.sync.started" | "connector.sync.completed" | "connector.sync.failed" | "webhook.test";

export type WebhookInput = { url: string, events: Array<string>, collections?: Array<string>, };

export type WebhookList = { webhooks: Array<Webhook>, total: number | null, next_cursor: string | null, };

export type WebhookTestResult = { status: WebhookDeliveryStatus, status_code: number | null, error: string | null, };

export type WebhookUpdate = { url?: string, events?: Array<string>, collections?: Array<string> | null, active?: boolean, };

export type Whoami = { authenticated: boolean, auth_method: AuthMethod, user_id: string | null, user_email: string, display_name: string, role: Role, api_key_id: string | null, api_key_name: string | null, scopes: Array<string> | null, collection: string | null, tenant: string | null, mcp: boolean, };

export type WorkerStats = { online: boolean, status: string, workers: number, heartbeat_at: string | null, heartbeat_age_seconds: number | null, };
