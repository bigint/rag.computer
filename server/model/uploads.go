package model

import (
	"time"

	"github.com/google/uuid"
)

type UploadSessionInput struct {
	TotalFiles int            `json:"total_files"`
	TotalBytes int64          `json:"total_bytes"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

type UploadSessionItem struct {
	ID             uuid.UUID       `json:"id"`
	ClientItemID   string          `json:"client_item_id"`
	DocumentID     *uuid.UUID      `json:"document_id"`
	Filename       string          `json:"filename"`
	FileType       string          `json:"file_type"`
	FileSize       int64           `json:"file_size"`
	ContentHash    *string         `json:"content_hash"`
	Status         string          `json:"status"`
	DocumentStatus *DocumentStatus `json:"document_status"`
	ErrorMessage   *string         `json:"error_message"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

type UploadSession struct {
	ID              uuid.UUID           `json:"id"`
	CollectionID    uuid.UUID           `json:"collection_id"`
	CollectionName  string              `json:"collection_name"`
	Status          string              `json:"status"`
	TotalFiles      int                 `json:"total_files"`
	TotalBytes      int64               `json:"total_bytes"`
	UploadedFiles   int                 `json:"uploaded_files"`
	QueuedFiles     int                 `json:"queued_files"`
	ProcessingFiles int                 `json:"processing_files"`
	CompletedFiles  int                 `json:"completed_files"`
	FailedFiles     int                 `json:"failed_files"`
	CanceledFiles   int                 `json:"canceled_files"`
	ActiveFiles     int                 `json:"active_files"`
	RecentItems     []UploadSessionItem `json:"recent_items"`
	Metadata        map[string]any      `json:"metadata"`
	CreatedAt       time.Time           `json:"created_at"`
	UpdatedAt       time.Time           `json:"updated_at"`
	ClosedAt        *time.Time          `json:"closed_at"`
}

type UploadSessionFile struct {
	Item    UploadSessionItem `json:"item"`
	Session UploadSession     `json:"session"`
}

func uploadsDeclarations() []declaration {
	return []declaration{
		typeOf(UploadSessionInput{}),
		typeOf(UploadSessionItem{}),
		typeOf(UploadSession{}),
		typeOf(UploadSessionFile{}),
	}
}
