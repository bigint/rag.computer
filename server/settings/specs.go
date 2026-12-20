package settings

type Kind string

const (
	KindBool       Kind = "bool"
	KindInt        Kind = "int"
	KindFloat      Kind = "float"
	KindString     Kind = "string"
	KindStringList Kind = "string_list"
	KindIntList    Kind = "int_list"
	KindSelect     Kind = "select"
	KindSecret     Kind = "secret"
)

type Group string

const (
	GroupSecurity  Group = "security"
	GroupIngestion Group = "ingestion"
	GroupQueue     Group = "queue"
	GroupSearch    Group = "search"
	GroupChat      Group = "chat"
	GroupWebhooks  Group = "webhooks"
	GroupRetention Group = "retention"
)

type Spec struct {
	Key         string   `json:"key"`
	Group       Group    `json:"group"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Kind        Kind     `json:"kind"`
	Default     any      `json:"default"`
	Options     []string `json:"options"`
	Min         *float64 `json:"min"`
	Max         *float64 `json:"max"`
	Secret      bool     `json:"secret"`
}

const (
	CORSOrigins                   = "cors_origins"
	TrustedProxies                = "trusted_proxies"
	SessionCookieSecure           = "session_cookie_secure"
	SessionCookieSameSite         = "session_cookie_samesite"
	SessionCookieDomain           = "session_cookie_domain"
	AllowedEmbeddingBaseURLs      = "allowed_embedding_base_urls"
	AllowPrivateEmbeddingBaseURLs = "allow_private_embedding_base_urls"
	AllowedChatBaseURLs           = "allowed_chat_base_urls"
	AllowPrivateChatBaseURLs      = "allow_private_chat_base_urls"
	AllowLocalWebhooks            = "allow_local_webhooks"
	EmbeddingCacheMode            = "embedding_cache_mode"

	MaxUploadSizeMB        = "max_upload_size_mb"
	MaxBatchUploadSizeMB   = "max_batch_upload_size_mb"
	MaxUploadSessionFiles  = "max_upload_session_files"
	MaxUploadSessionSizeMB = "max_upload_session_size_mb"
	ConversionOCREnabled   = "conversion_ocr_enabled"
	ConversionTimeout      = "conversion_timeout"
	IngestionBatchSize     = "ingestion_batch_size"
	MaxVectorUpsertCount   = "max_vector_upsert_count"
	MaxVectorDeleteCount   = "max_vector_delete_count"
	MaxVectorTextChars     = "max_vector_text_chars"
	MaxVectorMetadataBytes = "max_vector_metadata_bytes"
	QueueMaxDepth          = "queue_max_depth"
	ConnectorMaxDeletePct  = "connector_max_delete_percent"
	ConnectorDownloadConc  = "connector_download_concurrency"
	EmbeddingConcurrency   = "embedding_concurrency"
	QueryEmbeddingCacheTTL = "query_embedding_cache_ttl"
	EmbeddingProvider      = "embedding_provider"
	EmbeddingModel         = "embedding_model"
	EmbeddingDimension     = "embedding_dimension"
	EmbeddingBaseURL       = "embedding_base_url"
	EmbeddingAPIKey        = "embedding_api_key"
	ChatProvider           = "chat_provider"
	ChatModel              = "chat_model"
	ChatBaseURL            = "chat_base_url"
	ChatTemperature        = "chat_temperature"
	ChatMaxContextChars    = "chat_max_context_chars"
	ChatAPIKey             = "chat_api_key"
	WebhookDeliveryTimeout = "webhook_delivery_timeout"
	WebhookRetryDelays     = "webhook_retry_delays"
	WebhookMaxCount        = "webhook_max_count"
	QueryLogRetentionDays  = "query_log_retention_days"
	AccessLogRetentionDays = "access_log_retention_days"
	WebhookDeliveryRetDays = "webhook_delivery_retention_days"
	UploadSessionRetHours  = "upload_session_item_retention_hours"
	EmbeddingCacheRetDays  = "embedding_cache_retention_days"
	EmbeddingCacheMaxRows  = "embedding_cache_max_rows"
)

var embeddingProviders = []string{"openai", "openai_compatible", "cohere", "voyage"}

var specs = []Spec{
	stringList(GroupSecurity, CORSOrigins, "CORS origins",
		"Browser origins allowed to call the API with credentials."),
	stringList(GroupSecurity, TrustedProxies, "Trusted proxies",
		"CIDR ranges trusted for forwarded client IP headers."),
	boolean(GroupSecurity, SessionCookieSecure, "Secure session cookie", false,
		"Send the admin session cookie only over HTTPS."),
	choice(GroupSecurity, SessionCookieSameSite, "Session SameSite", "lax", []string{"lax", "strict", "none"},
		"Browser SameSite policy for admin sessions."),
	text(GroupSecurity, SessionCookieDomain, "Session cookie domain", nil,
		"Optional cookie domain for split frontend and API deployments."),
	stringList(GroupSecurity, AllowedEmbeddingBaseURLs, "Allowed embedding base URLs",
		"Explicit external embedding endpoints allowed by outbound URL policy."),
	boolean(GroupSecurity, AllowPrivateEmbeddingBaseURLs, "Private embedding URLs", false,
		"Allow embedding endpoints on private networks."),
	stringList(GroupSecurity, AllowedChatBaseURLs, "Allowed chat base URLs",
		"Explicit external chat endpoints allowed by outbound URL policy."),
	boolean(GroupSecurity, AllowPrivateChatBaseURLs, "Private chat URLs", false,
		"Allow chat endpoints on private networks."),
	boolean(GroupSecurity, AllowLocalWebhooks, "Local webhook URLs", false,
		"Allow webhook delivery to loopback URLs."),
	choice(GroupSecurity, EmbeddingCacheMode, "Embedding cache mode", "encrypted", []string{"encrypted", "disabled"},
		"Persistent chunk embedding cache behavior."),

	integer(GroupIngestion, MaxUploadSizeMB, "Max upload size", 64, 1, 1024,
		"Maximum size for a single uploaded document in MB."),
	integer(GroupIngestion, MaxBatchUploadSizeMB, "Max batch upload size", 128, 1, 102400,
		"Maximum aggregate size for a batch upload in MB."),
	integer(GroupIngestion, MaxUploadSessionFiles, "Max upload session files", 10000, 1, 100000,
		"Maximum files accepted by a resumable upload session."),
	integer(GroupIngestion, MaxUploadSessionSizeMB, "Max upload session size", 102400, 1, 1048576,
		"Maximum aggregate size for a resumable upload session in MB."),
	boolean(GroupIngestion, ConversionOCREnabled, "OCR", true,
		"Run OCR on scanned pages and images when converting documents."),
	integer(GroupIngestion, ConversionTimeout, "Conversion timeout", 300, 10, 86400,
		"Document conversion timeout in seconds."),
	integer(GroupIngestion, IngestionBatchSize, "Ingestion batch size", 512, 1, 4096,
		"Chunks embedded and inserted per batch; batches run in parallel up to the embedding concurrency."),
	integer(GroupIngestion, MaxVectorUpsertCount, "Max vector upsert count", 1000, 1, 1000000,
		"Maximum vectors accepted by one raw vector upsert request."),
	integer(GroupIngestion, MaxVectorDeleteCount, "Max vector delete count", 10000, 1, 1000000,
		"Maximum vector IDs accepted by one raw vector delete request."),
	integer(GroupIngestion, MaxVectorTextChars, "Max vector text chars", 100000, 0, 10000000,
		"Maximum text characters accepted on one raw vector entry."),
	integer(GroupIngestion, MaxVectorMetadataBytes, "Max vector metadata bytes", 65536, 0, 10485760,
		"Maximum JSON metadata bytes accepted on one raw vector entry."),

	integer(GroupQueue, QueueMaxDepth, "Queue max depth", 10000, 1, 10000000,
		"Maximum pending ingestion jobs before uploads are rejected."),
	integer(GroupQueue, ConnectorMaxDeletePct, "Connector max delete percent", 50, 1, 100,
		"Maximum percent of a connector source's tracked files one sync may remove before the deletion phase is aborted as a safety check."),
	integer(GroupQueue, ConnectorDownloadConc, "Connector download concurrency", 10, 1, 64,
		"Concurrent file downloads per connector sync page."),

	integer(GroupSearch, EmbeddingConcurrency, "Embedding concurrency", 8, 1, 1024,
		"Ceiling on concurrent embedding requests per endpoint; the limiter backs off below this on rate limits and recovers toward it."),
	integer(GroupSearch, QueryEmbeddingCacheTTL, "Query embedding cache TTL", 300, 0, 604800,
		"Query embedding cache TTL in seconds."),
	choice(GroupSearch, EmbeddingProvider, "Default embedding provider", "openai", embeddingProviders,
		"Fallback embedding provider for collections created without a preset."),
	text(GroupSearch, EmbeddingModel, "Default embedding model", "text-embedding-3-small",
		"Fallback embedding model for collections created without a preset."),
	integer(GroupSearch, EmbeddingDimension, "Default embedding dimension", 1536, 64, 4096,
		"Fallback vector dimension for collections created without a preset."),
	text(GroupSearch, EmbeddingBaseURL, "Default embedding base URL", nil,
		"Optional fallback OpenAI-compatible embedding base URL."),
	secret(GroupSearch, EmbeddingAPIKey, "Default embedding API key",
		"Optional fallback provider key for collections created without a preset."),

	choice(GroupChat, ChatProvider, "Default chat provider", "openai", []string{"openai", "openai_compatible"},
		"Default provider for chat answers."),
	text(GroupChat, ChatModel, "Default chat model", "gpt-4.1",
		"Default model for chat answers."),
	text(GroupChat, ChatBaseURL, "Chat base URL", nil,
		"Optional OpenAI-compatible chat API base URL."),
	float(GroupChat, ChatTemperature, "Chat temperature", 0.2, 0, 2,
		"Default sampling temperature for chat completions."),
	integer(GroupChat, ChatMaxContextChars, "Max context characters", 120000, 1000, 2000000,
		"Retrieved source characters included in model context."),
	secret(GroupChat, ChatAPIKey, "Chat API key",
		"Instance provider key for chat answers when the request and the user's preferences carry none."),

	integer(GroupWebhooks, WebhookDeliveryTimeout, "Delivery timeout", 10, 1, 300,
		"Webhook delivery timeout in seconds."),
	intList(GroupWebhooks, WebhookRetryDelays, "Retry delays", []int{10, 30, 90},
		"Webhook retry delays in seconds."),
	integer(GroupWebhooks, WebhookMaxCount, "Max webhooks", 50, 0, 10000,
		"Maximum configured webhooks per instance."),

	integer(GroupRetention, QueryLogRetentionDays, "Query log retention", 90, 1, 3650,
		"Days to keep query logs."),
	integer(GroupRetention, AccessLogRetentionDays, "Access log retention", 90, 1, 3650,
		"Days to keep access logs."),
	integer(GroupRetention, WebhookDeliveryRetDays, "Webhook delivery retention", 90, 1, 3650,
		"Days to keep webhook delivery attempts."),
	integer(GroupRetention, UploadSessionRetHours, "Upload session retention", 168, 1, 87600,
		"Hours to keep upload-session item history."),
	integer(GroupRetention, EmbeddingCacheRetDays, "Embedding cache retention", 30, 0, 3650,
		"Days to keep persistent embedding-cache rows after last use."),
	integer(GroupRetention, EmbeddingCacheMaxRows, "Embedding cache max rows", 0, 0, 1000000000,
		"Maximum embedding-cache rows to keep (0 = unlimited); least-recently-used rows are evicted."),
}

func boolean(group Group, key, label string, value bool, description string) Spec {
	return Spec{Key: key, Group: group, Label: label, Description: description, Kind: KindBool, Default: value, Options: []string{}}
}

func integer(group Group, key, label string, value, low, high int, description string) Spec {
	return Spec{Key: key, Group: group, Label: label, Description: description, Kind: KindInt, Default: value,
		Options: []string{}, Min: bound(float64(low)), Max: bound(float64(high))}
}

func float(group Group, key, label string, value, low, high float64, description string) Spec {
	return Spec{Key: key, Group: group, Label: label, Description: description, Kind: KindFloat, Default: value,
		Options: []string{}, Min: bound(low), Max: bound(high)}
}

func text(group Group, key, label string, value any, description string) Spec {
	return Spec{Key: key, Group: group, Label: label, Description: description, Kind: KindString, Default: value, Options: []string{}}
}

func choice(group Group, key, label string, value string, options []string, description string) Spec {
	return Spec{Key: key, Group: group, Label: label, Description: description, Kind: KindSelect, Default: value, Options: options}
}

func stringList(group Group, key, label string, description string) Spec {
	return Spec{Key: key, Group: group, Label: label, Description: description, Kind: KindStringList, Default: []string{}, Options: []string{}}
}

func intList(group Group, key, label string, value []int, description string) Spec {
	return Spec{Key: key, Group: group, Label: label, Description: description, Kind: KindIntList, Default: value, Options: []string{}}
}

func secret(group Group, key, label string, description string) Spec {
	return Spec{Key: key, Group: group, Label: label, Description: description, Kind: KindSecret, Options: []string{}, Secret: true}
}

func bound(value float64) *float64 {
	return &value
}
