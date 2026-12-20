package model

import (
	"time"

	"github.com/google/uuid"
)

type AccessLogEntry struct {
	ID             uuid.UUID      `json:"id"`
	ActorID        *uuid.UUID     `json:"actor_id"`
	ActorEmail     *string        `json:"actor_email"`
	APIKeyID       *uuid.UUID     `json:"api_key_id"`
	APIKeyName     *string        `json:"api_key_name"`
	AuthMethod     *string        `json:"auth_method"`
	Action         string         `json:"action"`
	ResourceType   string         `json:"resource_type"`
	ResourceID     *string        `json:"resource_id"`
	CollectionName *string        `json:"collection_name"`
	Method         string         `json:"method"`
	Path           string         `json:"path"`
	Route          *string        `json:"route"`
	StatusCode     int            `json:"status_code"`
	Success        bool           `json:"success"`
	LatencyMs      float64        `json:"latency_ms"`
	RequestID      *string        `json:"request_id"`
	Metadata       map[string]any `json:"metadata"`
	IP             *string        `json:"ip"`
	UserAgent      *string        `json:"user_agent"`
	CreatedAt      time.Time      `json:"created_at"`
}

type AccessLogList struct {
	Entries    []AccessLogEntry `json:"entries"`
	Total      *int             `json:"total"`
	NextCursor *string          `json:"next_cursor"`
}

type AccessLogBucket struct {
	Label        string   `json:"label"`
	Count        int      `json:"count"`
	AvgLatencyMs *float64 `json:"avg_latency_ms"`
}

type AccessLogTimelinePoint struct {
	Bucket       time.Time `json:"bucket"`
	Events       int       `json:"events"`
	Errors       int       `json:"errors"`
	AvgLatencyMs float64   `json:"avg_latency_ms"`
}

type AccessLogOverview struct {
	WindowDays      int                      `json:"window_days"`
	TotalEvents     int                      `json:"total_events"`
	SuccessRate     float64                  `json:"success_rate"`
	ErrorRate       float64                  `json:"error_rate"`
	AvgLatencyMs    float64                  `json:"avg_latency_ms"`
	P95LatencyMs    float64                  `json:"p95_latency_ms"`
	UniqueUsers     int                      `json:"unique_users"`
	QueryEvents     int                      `json:"query_events"`
	ByAction        []AccessLogBucket        `json:"by_action"`
	LatencyByAction []AccessLogBucket        `json:"latency_by_action"`
	Timeline        []AccessLogTimelinePoint `json:"timeline"`
	Recent          []AccessLogEntry         `json:"recent"`
}

func accessDeclarations() []declaration {
	return []declaration{
		typeOf(AccessLogEntry{}),
		typeOf(AccessLogList{}),
		typeOf(AccessLogBucket{}),
		typeOf(AccessLogTimelinePoint{}),
		typeOf(AccessLogOverview{}),
	}
}
