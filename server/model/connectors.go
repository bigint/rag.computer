package model

import (
	"time"

	"github.com/google/uuid"
)

type ConnectorProvider string

const ConnectorS3 ConnectorProvider = "s3"

type ConnectorSourceStatus string

const (
	SourceIdle    ConnectorSourceStatus = "idle"
	SourceSyncing ConnectorSourceStatus = "syncing"
	SourceError   ConnectorSourceStatus = "error"
)

type ConnectorSourceType string

const SourcePrefix ConnectorSourceType = "prefix"

type ConnectorSyncTrigger string

const (
	TriggerInitial   ConnectorSyncTrigger = "initial"
	TriggerManual    ConnectorSyncTrigger = "manual"
	TriggerScheduled ConnectorSyncTrigger = "scheduled"
)

type ConnectorSyncStatus string

const (
	SyncPending  ConnectorSyncStatus = "pending"
	SyncRunning  ConnectorSyncStatus = "running"
	SyncComplete ConnectorSyncStatus = "complete"
	SyncFailed   ConnectorSyncStatus = "failed"
)

type ConnectorSource struct {
	ID                uuid.UUID             `json:"id"`
	Provider          ConnectorProvider     `json:"provider"`
	CollectionName    string                `json:"collection_name"`
	Bucket            string                `json:"bucket"`
	Prefix            string                `json:"prefix"`
	Region            string                `json:"region"`
	EndpointURL       *string               `json:"endpoint_url"`
	ForcePathStyle    bool                  `json:"force_path_style"`
	HasCredentials    bool                  `json:"has_credentials"`
	RootID            string                `json:"root_id"`
	RootName          string                `json:"root_name"`
	SourceType        ConnectorSourceType   `json:"source_type"`
	Status            ConnectorSourceStatus `json:"status"`
	ScheduleEnabled   bool                  `json:"schedule_enabled"`
	SyncIntervalHours int                   `json:"sync_interval_hours"`
	LastSyncAt        *time.Time            `json:"last_sync_at"`
	NextSyncAt        *time.Time            `json:"next_sync_at"`
	LastError         *string               `json:"last_error"`
	Metadata          map[string]any        `json:"metadata"`
	CreatedAt         time.Time             `json:"created_at"`
	UpdatedAt         time.Time             `json:"updated_at"`
}

type ConnectorSourceList struct {
	Sources []ConnectorSource `json:"sources"`
	Total   int               `json:"total"`
}

type ConnectorSourceInput struct {
	CollectionName    string         `json:"collection_name"`
	Bucket            string         `json:"bucket"`
	Prefix            string         `json:"prefix,omitempty"`
	Region            *string        `json:"region,omitempty" ts:"nullable"`
	EndpointURL       *string        `json:"endpoint_url,omitempty" ts:"nullable"`
	ForcePathStyle    bool           `json:"force_path_style,omitempty"`
	AccessKeyID       string         `json:"access_key_id"`
	SecretAccessKey   string         `json:"secret_access_key"`
	SessionToken      *string        `json:"session_token,omitempty" ts:"nullable"`
	ScheduleEnabled   *bool          `json:"schedule_enabled,omitempty"`
	SyncIntervalHours *int           `json:"sync_interval_hours,omitempty"`
	Metadata          map[string]any `json:"metadata,omitempty"`
}

type ConnectorSourceUpdate struct {
	Bucket            *string        `json:"bucket,omitempty"`
	Prefix            *string        `json:"prefix,omitempty"`
	Region            *string        `json:"region,omitempty" ts:"nullable"`
	EndpointURL       *string        `json:"endpoint_url,omitempty" ts:"nullable"`
	ForcePathStyle    *bool          `json:"force_path_style,omitempty"`
	AccessKeyID       *string        `json:"access_key_id,omitempty"`
	SecretAccessKey   *string        `json:"secret_access_key,omitempty"`
	SessionToken      *string        `json:"session_token,omitempty" ts:"nullable"`
	ScheduleEnabled   *bool          `json:"schedule_enabled,omitempty"`
	SyncIntervalHours *int           `json:"sync_interval_hours,omitempty"`
	Metadata          map[string]any `json:"metadata,omitempty" ts:"nullable"`
}

type ConnectorSyncJob struct {
	ID           uuid.UUID            `json:"id"`
	Provider     ConnectorProvider    `json:"provider"`
	SourceID     *uuid.UUID           `json:"source_id"`
	Trigger      ConnectorSyncTrigger `json:"trigger"`
	Status       ConnectorSyncStatus  `json:"status"`
	TotalFound   int                  `json:"total_found"`
	TotalCreated int                  `json:"total_created"`
	TotalUpdated int                  `json:"total_updated"`
	TotalSkipped int                  `json:"total_skipped"`
	TotalDeleted int                  `json:"total_deleted"`
	TotalFailed  int                  `json:"total_failed"`
	ErrorMessage *string              `json:"error_message"`
	Details      map[string]any       `json:"details"`
	StartedAt    *time.Time           `json:"started_at"`
	CompletedAt  *time.Time           `json:"completed_at"`
	CreatedAt    time.Time            `json:"created_at"`
	UpdatedAt    time.Time            `json:"updated_at"`
}

type ConnectorSyncJobList struct {
	Jobs  []ConnectorSyncJob `json:"jobs"`
	Total int                `json:"total"`
}

func connectorsDeclarations() []declaration {
	return []declaration{
		enumOf(ConnectorS3),
		enumOf(SourceIdle, SourceSyncing, SourceError),
		enumOf(SourcePrefix),
		enumOf(TriggerInitial, TriggerManual, TriggerScheduled),
		enumOf(SyncPending, SyncRunning, SyncComplete, SyncFailed),
		typeOf(ConnectorSource{}),
		typeOf(ConnectorSourceList{}),
		typeOf(ConnectorSourceInput{}),
		typeOf(ConnectorSourceUpdate{}),
		typeOf(ConnectorSyncJob{}),
		typeOf(ConnectorSyncJobList{}),
	}
}
