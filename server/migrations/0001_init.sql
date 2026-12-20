CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    email TEXT NOT NULL UNIQUE CHECK (email = lower(btrim(email)) AND email <> ''),
    password_hash TEXT NOT NULL CHECK (password_hash LIKE '$argon2id$%'),
    display_name TEXT NOT NULL DEFAULT '',
    role TEXT NOT NULL DEFAULT 'member' CHECK (role IN ('admin', 'member')),
    last_login_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX users_created_at ON users (created_at, id);

CREATE TABLE sessions (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_digest BYTEA NOT NULL UNIQUE CHECK (length(token_digest) = 32),
    created_at TIMESTAMPTZ NOT NULL,
    last_used_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX sessions_user_id ON sessions (user_id);
CREATE INDEX sessions_expires_at ON sessions (expires_at);

CREATE TABLE api_keys (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    user_id UUID REFERENCES users (id) ON DELETE CASCADE,
    name TEXT NOT NULL CHECK (name <> ''),
    key_digest BYTEA NOT NULL UNIQUE CHECK (length(key_digest) = 32),
    prefix TEXT NOT NULL,
    permissions JSONB NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(permissions) = 'object'),
    active BOOLEAN NOT NULL DEFAULT true,
    expires_at TIMESTAMPTZ,
    last_used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX api_keys_user_id ON api_keys (user_id);
CREATE INDEX api_keys_prefix ON api_keys (prefix);
CREATE INDEX api_keys_created_at ON api_keys (created_at DESC, id DESC);
CREATE INDEX api_keys_mcp_server_name ON api_keys (user_id, (permissions -> 'mcp' ->> 'server_name'))
    WHERE permissions ? 'mcp';

CREATE TABLE embedding_presets (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    name TEXT NOT NULL UNIQUE CHECK (name <> ''),
    provider TEXT NOT NULL CHECK (provider IN ('openai', 'openai_compatible', 'cohere', 'voyage')),
    model TEXT NOT NULL CHECK (model <> ''),
    api_key_sealed BYTEA NOT NULL,
    base_url TEXT,
    dimension INTEGER NOT NULL CHECK (dimension BETWEEN 64 AND 4096),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE collections (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    name TEXT NOT NULL UNIQUE CHECK (name ~ '^[a-zA-Z][a-zA-Z0-9_]*$' AND length(name) <= 128),
    description TEXT NOT NULL DEFAULT '',
    vector_table TEXT NOT NULL UNIQUE CHECK (vector_table ~ '^chunks_[0-9a-f]{32}$'),
    embedding_provider TEXT NOT NULL DEFAULT 'openai'
        CHECK (embedding_provider IN ('openai', 'openai_compatible', 'cohere', 'voyage')),
    embedding_model TEXT NOT NULL DEFAULT 'text-embedding-3-small',
    embedding_api_key_sealed BYTEA,
    embedding_base_url TEXT,
    embedding_preset_id UUID REFERENCES embedding_presets (id) ON DELETE RESTRICT,
    dimension INTEGER NOT NULL DEFAULT 1536 CHECK (dimension BETWEEN 1 AND 4096),
    chunk_size INTEGER NOT NULL DEFAULT 512 CHECK (chunk_size > 0),
    chunk_overlap INTEGER NOT NULL DEFAULT 50 CHECK (chunk_overlap >= 0 AND chunk_overlap < chunk_size),
    chunk_strategy TEXT NOT NULL DEFAULT 'paragraph' CHECK (chunk_strategy IN ('paragraph', 'recursive')),
    document_count INTEGER NOT NULL DEFAULT 0,
    default_top_k INTEGER NOT NULL DEFAULT 10 CHECK (default_top_k BETWEEN 1 AND 200),
    default_min_score DOUBLE PRECISION,
    default_search_mode TEXT NOT NULL DEFAULT 'semantic'
        CHECK (default_search_mode IN ('semantic', 'keyword', 'hybrid')),
    reranking_enabled BOOLEAN NOT NULL DEFAULT false,
    reranking_model TEXT NOT NULL DEFAULT 'rerank-v3.5',
    reranking_api_key_sealed BYTEA,
    multimodal_enabled BOOLEAN NOT NULL DEFAULT false,
    multimodal_enrichment_enabled BOOLEAN NOT NULL DEFAULT false
        CHECK (multimodal_enabled OR NOT multimodal_enrichment_enabled),
    tenant_field TEXT CHECK (length(tenant_field) <= 64),
    metadata_schema JSONB CHECK (metadata_schema IS NULL OR jsonb_typeof(metadata_schema) = 'object'),
    metadata JSONB NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(metadata) = 'object'),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX collections_embedding_preset_id ON collections (embedding_preset_id);
CREATE INDEX collections_created_at ON collections (created_at DESC, id DESC);

CREATE TABLE embedding_cache (
    content_hash TEXT NOT NULL,
    model_key TEXT NOT NULL,
    vector_sealed BYTEA NOT NULL,
    dimension INTEGER NOT NULL CHECK (dimension > 0),
    created_at TIMESTAMPTZ NOT NULL,
    last_hit_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (content_hash, model_key)
);
CREATE INDEX embedding_cache_last_hit_at ON embedding_cache (last_hit_at);

CREATE TABLE documents (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    collection_id UUID NOT NULL REFERENCES collections (id) ON DELETE CASCADE,
    filename TEXT NOT NULL,
    file_type TEXT NOT NULL DEFAULT '',
    file_size BIGINT NOT NULL DEFAULT 0 CHECK (file_size >= 0),
    file_path TEXT NOT NULL DEFAULT '',
    chunk_count INTEGER NOT NULL DEFAULT 0,
    token_count BIGINT NOT NULL DEFAULT 0,
    multimodal_element_count INTEGER NOT NULL DEFAULT 0,
    content_hash TEXT,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'ready', 'failed')),
    error_message TEXT,
    metadata JSONB NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(metadata) = 'object'),
    progress JSONB NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(progress) = 'object'),
    attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    run_after TIMESTAMPTZ NOT NULL DEFAULT now(),
    lease_until TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX documents_collection_id ON documents (collection_id, created_at DESC, id DESC);
CREATE INDEX documents_collection_status ON documents (collection_id, status, created_at DESC);
CREATE INDEX documents_collection_content_hash ON documents (collection_id, content_hash)
    WHERE content_hash IS NOT NULL;
CREATE INDEX documents_created_at ON documents (created_at);
CREATE INDEX documents_status_run_after ON documents (status, run_after);
CREATE INDEX documents_lease_until ON documents (lease_until) WHERE status = 'processing';

CREATE TABLE document_elements (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    document_id UUID NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
    collection_id UUID NOT NULL REFERENCES collections (id) ON DELETE CASCADE,
    element_index INTEGER NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('text', 'heading', 'table', 'image', 'equation', 'unknown')),
    text TEXT NOT NULL DEFAULT '',
    summary TEXT,
    caption TEXT,
    asset_path TEXT,
    page_no INTEGER,
    bbox JSONB,
    char_start INTEGER,
    char_end INTEGER,
    surrounding_context TEXT,
    metadata JSONB NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(metadata) = 'object'),
    enrichment_status TEXT NOT NULL DEFAULT 'not_requested'
        CHECK (enrichment_status IN ('not_requested', 'pending', 'ready', 'failed')),
    enrichment_error TEXT,
    enrichment_attempts INTEGER NOT NULL DEFAULT 0 CHECK (enrichment_attempts >= 0),
    enrichment_run_after TIMESTAMPTZ NOT NULL DEFAULT now(),
    enrichment_lease_until TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE (document_id, element_index)
);
CREATE INDEX document_elements_collection_id ON document_elements (collection_id, kind);
CREATE INDEX document_elements_enrichment ON document_elements (enrichment_status, enrichment_run_after);

CREATE TABLE chat_question_suggestions (
    collection_id UUID PRIMARY KEY REFERENCES collections (id) ON DELETE CASCADE,
    questions JSONB NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(questions) = 'array'),
    model TEXT,
    generated_by UUID REFERENCES users (id) ON DELETE SET NULL,
    generated_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX chat_question_suggestions_generated_by ON chat_question_suggestions (generated_by);

CREATE TABLE upload_sessions (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    collection_id UUID NOT NULL REFERENCES collections (id) ON DELETE CASCADE,
    collection_name TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'preparing'
        CHECK (status IN ('preparing', 'uploading', 'ingesting', 'complete', 'failed', 'canceled')),
    total_files INTEGER NOT NULL DEFAULT 0 CHECK (total_files >= 0),
    total_bytes BIGINT NOT NULL DEFAULT 0 CHECK (total_bytes >= 0),
    uploaded_files INTEGER NOT NULL DEFAULT 0,
    queued_files INTEGER NOT NULL DEFAULT 0,
    completed_files INTEGER NOT NULL DEFAULT 0,
    failed_files INTEGER NOT NULL DEFAULT 0,
    canceled_files INTEGER NOT NULL DEFAULT 0,
    created_by UUID REFERENCES users (id) ON DELETE SET NULL,
    closed_at TIMESTAMPTZ,
    metadata JSONB NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(metadata) = 'object'),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX upload_sessions_collection_id ON upload_sessions (collection_id, created_at);
CREATE INDEX upload_sessions_status ON upload_sessions (status);
CREATE INDEX upload_sessions_created_by ON upload_sessions (created_by);

CREATE TABLE upload_session_items (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    session_id UUID NOT NULL REFERENCES upload_sessions (id) ON DELETE CASCADE,
    client_item_id TEXT NOT NULL,
    document_id UUID REFERENCES documents (id) ON DELETE SET NULL,
    filename TEXT NOT NULL,
    file_type TEXT NOT NULL DEFAULT '',
    file_size BIGINT NOT NULL DEFAULT 0 CHECK (file_size >= 0),
    content_hash TEXT,
    storage_key TEXT,
    status TEXT NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'complete', 'failed', 'canceled')),
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE (session_id, client_item_id)
);
CREATE INDEX upload_session_items_document_id ON upload_session_items (document_id);
CREATE INDEX upload_session_items_status ON upload_session_items (status);

CREATE TABLE instance_settings (
    key TEXT PRIMARY KEY,
    value JSONB,
    secret_sealed BYTEA,
    updated_by UUID REFERENCES users (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX instance_settings_updated_by ON instance_settings (updated_by);

CREATE TABLE user_preferences (
    user_id UUID PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    data JSONB NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(data) = 'object'),
    chat_openai_key_sealed BYTEA,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE webhooks (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    url TEXT NOT NULL CHECK (url <> ''),
    secret_sealed BYTEA NOT NULL,
    events TEXT[] NOT NULL CHECK (cardinality(events) > 0),
    collections TEXT[],
    active BOOLEAN NOT NULL DEFAULT true,
    created_by UUID REFERENCES users (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX webhooks_created_by ON webhooks (created_by);
CREATE INDEX webhooks_active ON webhooks (active);
CREATE INDEX webhooks_created_at ON webhooks (created_at DESC, id DESC);

CREATE TABLE webhook_deliveries (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    webhook_id UUID NOT NULL REFERENCES webhooks (id) ON DELETE CASCADE,
    event TEXT NOT NULL,
    payload JSONB NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'delivered', 'failed')),
    attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    last_status_code INTEGER,
    last_error TEXT,
    next_retry_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    completed_at TIMESTAMPTZ
);
CREATE INDEX webhook_deliveries_webhook_id ON webhook_deliveries (webhook_id, created_at DESC, id DESC);
CREATE INDEX webhook_deliveries_pending ON webhook_deliveries (status, next_retry_at, created_at);
CREATE INDEX webhook_deliveries_created_at ON webhook_deliveries (created_at);

CREATE TABLE query_log (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    collection_id UUID REFERENCES collections (id) ON DELETE CASCADE,
    collection_name TEXT NOT NULL,
    query TEXT NOT NULL,
    top_k INTEGER NOT NULL,
    result_count INTEGER NOT NULL DEFAULT 0,
    avg_score DOUBLE PRECISION,
    latency_ms DOUBLE PRECISION,
    search_mode TEXT NOT NULL DEFAULT 'semantic' CHECK (search_mode IN ('semantic', 'keyword', 'hybrid')),
    created_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX query_log_collection_id ON query_log (collection_id, created_at);
CREATE INDEX query_log_collection_name ON query_log (collection_name, created_at);
CREATE INDEX query_log_created_at ON query_log (created_at);

CREATE TABLE audit_log (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    actor_id UUID REFERENCES users (id) ON DELETE SET NULL,
    actor_email TEXT,
    api_key_id UUID REFERENCES api_keys (id) ON DELETE SET NULL,
    action TEXT NOT NULL,
    resource_type TEXT NOT NULL,
    resource_id TEXT,
    metadata JSONB NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(metadata) = 'object'),
    ip TEXT,
    user_agent TEXT,
    created_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX audit_log_actor_id ON audit_log (actor_id);
CREATE INDEX audit_log_api_key_id ON audit_log (api_key_id);
CREATE INDEX audit_log_action ON audit_log (action, created_at DESC);
CREATE INDEX audit_log_resource_type ON audit_log (resource_type, created_at DESC);
CREATE INDEX audit_log_created_at ON audit_log (created_at DESC, id DESC);

CREATE FUNCTION audit_log_keep_content() RETURNS trigger AS $$
BEGIN
    IF OLD.id IS DISTINCT FROM NEW.id
        OR OLD.actor_email IS DISTINCT FROM NEW.actor_email
        OR OLD.action IS DISTINCT FROM NEW.action
        OR OLD.resource_type IS DISTINCT FROM NEW.resource_type
        OR OLD.resource_id IS DISTINCT FROM NEW.resource_id
        OR OLD.metadata IS DISTINCT FROM NEW.metadata
        OR OLD.ip IS DISTINCT FROM NEW.ip
        OR OLD.user_agent IS DISTINCT FROM NEW.user_agent
        OR OLD.created_at IS DISTINCT FROM NEW.created_at
        OR (NEW.actor_id IS NOT NULL AND OLD.actor_id IS DISTINCT FROM NEW.actor_id)
        OR (NEW.api_key_id IS NOT NULL AND OLD.api_key_id IS DISTINCT FROM NEW.api_key_id)
    THEN
        RAISE EXCEPTION 'audit_log content is immutable';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE FUNCTION audit_log_keep_rows() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'audit_log rows cannot be deleted';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER audit_log_no_content_update BEFORE UPDATE ON audit_log
    FOR EACH ROW EXECUTE FUNCTION audit_log_keep_content();
CREATE TRIGGER audit_log_no_delete BEFORE DELETE ON audit_log
    FOR EACH ROW EXECUTE FUNCTION audit_log_keep_rows();

CREATE TABLE access_log (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    actor_id UUID REFERENCES users (id) ON DELETE SET NULL,
    actor_email TEXT,
    api_key_id UUID REFERENCES api_keys (id) ON DELETE SET NULL,
    api_key_name TEXT,
    auth_method TEXT,
    action TEXT NOT NULL DEFAULT 'http.request',
    resource_type TEXT NOT NULL DEFAULT 'http',
    resource_id TEXT,
    collection_name TEXT,
    method TEXT NOT NULL,
    path TEXT NOT NULL,
    route TEXT,
    status_code INTEGER NOT NULL,
    success BOOLEAN NOT NULL,
    latency_ms DOUBLE PRECISION NOT NULL,
    request_id TEXT,
    metadata JSONB NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(metadata) = 'object'),
    ip TEXT,
    user_agent TEXT,
    created_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX access_log_actor_id ON access_log (actor_id, created_at DESC);
CREATE INDEX access_log_api_key_id ON access_log (api_key_id);
CREATE INDEX access_log_action ON access_log (action, created_at DESC);
CREATE INDEX access_log_collection_name ON access_log (collection_name, created_at DESC);
CREATE INDEX access_log_created_at ON access_log (created_at DESC, id DESC);
CREATE INDEX access_log_status_code ON access_log (status_code);
CREATE INDEX access_log_success ON access_log (success, created_at DESC);

CREATE TABLE connector_sources (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    provider TEXT NOT NULL CHECK (provider <> ''),
    collection_id UUID NOT NULL REFERENCES collections (id) ON DELETE CASCADE,
    collection_name TEXT NOT NULL,
    tenant_id TEXT,
    root_id TEXT NOT NULL,
    root_name TEXT NOT NULL,
    source_type TEXT NOT NULL DEFAULT 'prefix' CHECK (source_type IN ('prefix')),
    status TEXT NOT NULL DEFAULT 'idle' CHECK (status IN ('idle', 'syncing', 'error')),
    schedule_enabled BOOLEAN NOT NULL DEFAULT true,
    sync_interval_hours INTEGER NOT NULL DEFAULT 24 CHECK (sync_interval_hours BETWEEN 1 AND 720),
    last_sync_at TIMESTAMPTZ,
    next_sync_at TIMESTAMPTZ,
    last_error TEXT,
    metadata JSONB NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(metadata) = 'object'),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE (provider, collection_id, root_id)
);
CREATE INDEX connector_sources_collection_id ON connector_sources (collection_id);
CREATE INDEX connector_sources_next_sync_at ON connector_sources (next_sync_at) WHERE schedule_enabled;

CREATE TABLE connector_source_credentials (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    source_id UUID NOT NULL UNIQUE REFERENCES connector_sources (id) ON DELETE CASCADE,
    access_key_id_sealed BYTEA NOT NULL,
    secret_access_key_sealed BYTEA NOT NULL,
    session_token_sealed BYTEA,
    region TEXT NOT NULL DEFAULT 'us-east-1',
    endpoint_url TEXT,
    force_path_style BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE connector_documents (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    source_id UUID NOT NULL REFERENCES connector_sources (id) ON DELETE CASCADE,
    document_id UUID NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
    remote_id TEXT NOT NULL,
    remote_name TEXT NOT NULL,
    remote_mime_type TEXT NOT NULL DEFAULT '',
    remote_checksum TEXT,
    remote_version TEXT,
    remote_modified_time TIMESTAMPTZ,
    content_hash TEXT,
    web_url TEXT,
    status TEXT NOT NULL DEFAULT 'active',
    last_seen_job_id UUID,
    metadata JSONB NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(metadata) = 'object'),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE (source_id, remote_id)
);
CREATE INDEX connector_documents_document_id ON connector_documents (document_id);
CREATE INDEX connector_documents_last_seen_job_id ON connector_documents (source_id, last_seen_job_id);

CREATE TABLE connector_sync_jobs (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    provider TEXT NOT NULL CHECK (provider <> ''),
    source_id UUID REFERENCES connector_sources (id) ON DELETE SET NULL,
    trigger TEXT NOT NULL CHECK (trigger IN ('initial', 'manual', 'scheduled')),
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'complete', 'failed')),
    started_by UUID REFERENCES users (id) ON DELETE SET NULL,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    lease_until TIMESTAMPTZ,
    total_found INTEGER NOT NULL DEFAULT 0,
    total_created INTEGER NOT NULL DEFAULT 0,
    total_updated INTEGER NOT NULL DEFAULT 0,
    total_skipped INTEGER NOT NULL DEFAULT 0,
    total_deleted INTEGER NOT NULL DEFAULT 0,
    total_failed INTEGER NOT NULL DEFAULT 0,
    error_message TEXT,
    details JSONB NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(details) = 'object'),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX connector_sync_jobs_source_id ON connector_sync_jobs (source_id, created_at);
CREATE INDEX connector_sync_jobs_status ON connector_sync_jobs (status, created_at);
CREATE INDEX connector_sync_jobs_started_by ON connector_sync_jobs (started_by);

CREATE TABLE idempotency_keys (
    principal_key TEXT NOT NULL,
    key TEXT NOT NULL,
    method TEXT NOT NULL,
    path TEXT NOT NULL,
    body_digest BYTEA NOT NULL,
    status INTEGER,
    response BYTEA,
    content_type TEXT,
    created_at TIMESTAMPTZ NOT NULL,
    completed_at TIMESTAMPTZ,
    PRIMARY KEY (principal_key, key)
);
CREATE INDEX idempotency_keys_created_at ON idempotency_keys (created_at);

CREATE TABLE vault_check (
    id BIGINT PRIMARY KEY CHECK (id = 1),
    value BYTEA NOT NULL
);
