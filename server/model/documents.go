package model

import (
	"time"

	"github.com/google/uuid"
)

type DocumentStatus string

const (
	DocumentPending    DocumentStatus = "pending"
	DocumentProcessing DocumentStatus = "processing"
	DocumentReady      DocumentStatus = "ready"
	DocumentFailed     DocumentStatus = "failed"
)

type DocumentProgress struct {
	DocumentID     uuid.UUID      `json:"document_id"`
	CollectionName string         `json:"collection_name"`
	Step           string         `json:"step"`
	Status         string         `json:"status"`
	Message        string         `json:"message"`
	Progress       float64        `json:"progress"`
	Detail         map[string]any `json:"detail"`
}

type Document struct {
	ID                     uuid.UUID        `json:"id"`
	CollectionID           uuid.UUID        `json:"collection_id"`
	Filename               string           `json:"filename"`
	FileType               string           `json:"file_type"`
	FileSize               int64            `json:"file_size"`
	ChunkCount             int              `json:"chunk_count"`
	MultimodalElementCount int              `json:"multimodal_element_count"`
	Status                 DocumentStatus   `json:"status"`
	ErrorMessage           *string          `json:"error_message"`
	Metadata               map[string]any   `json:"metadata"`
	ContentHash            *string          `json:"content_hash"`
	Deduped                bool             `json:"deduped"`
	Progress               DocumentProgress `json:"progress"`
	CreatedAt              time.Time        `json:"created_at"`
	UpdatedAt              time.Time        `json:"updated_at"`
}

type GlobalDocument struct {
	Document
	CollectionName string `json:"collection_name"`
}

type DocumentList struct {
	Documents  []Document `json:"documents"`
	Total      *int       `json:"total"`
	NextCursor *string    `json:"next_cursor"`
}

type GlobalDocumentList struct {
	Documents  []GlobalDocument `json:"documents"`
	Total      *int             `json:"total"`
	NextCursor *string          `json:"next_cursor"`
}

type DocumentIDs struct {
	DocumentIDs []string `json:"document_ids"`
}

type DocumentStatusItem struct {
	ID                     uuid.UUID        `json:"id"`
	Status                 DocumentStatus   `json:"status"`
	ErrorMessage           *string          `json:"error_message"`
	ChunkCount             int              `json:"chunk_count"`
	MultimodalElementCount int              `json:"multimodal_element_count"`
	Progress               DocumentProgress `json:"progress"`
}

type DocumentStatusList struct {
	Documents []DocumentStatusItem `json:"documents"`
	Total     int                  `json:"total"`
}

type DocumentBatch struct {
	Documents []Document `json:"documents"`
	Total     int        `json:"total"`
}

type DocumentBatchError struct {
	DocumentID string `json:"document_id"`
	Error      string `json:"error"`
}

type DocumentBatchDelete struct {
	Status  string               `json:"status"`
	Deleted int                  `json:"deleted"`
	Errors  []DocumentBatchError `json:"errors"`
}

type DocumentBatchReprocess struct {
	Status string               `json:"status"`
	Queued int                  `json:"queued"`
	Errors []DocumentBatchError `json:"errors"`
}

type DocumentChunk struct {
	ID         string         `json:"id"`
	DocumentID *string        `json:"document_id"`
	Text       string         `json:"text"`
	ChunkIndex int            `json:"chunk_index"`
	Metadata   map[string]any `json:"metadata"`
}

type DocumentChunkList struct {
	Chunks []DocumentChunk `json:"chunks"`
	Total  int             `json:"total"`
}

type DocumentElement struct {
	ID                 uuid.UUID      `json:"id"`
	DocumentID         uuid.UUID      `json:"document_id"`
	CollectionID       uuid.UUID      `json:"collection_id"`
	ElementIndex       int            `json:"element_index"`
	Kind               string         `json:"kind"`
	Text               string         `json:"text"`
	Summary            *string        `json:"summary"`
	Caption            *string        `json:"caption"`
	AssetPath          *string        `json:"asset_path"`
	PageNo             *int           `json:"page_no"`
	BBox               any            `json:"bbox"`
	CharStart          *int           `json:"char_start"`
	CharEnd            *int           `json:"char_end"`
	SurroundingContext *string        `json:"surrounding_context"`
	Metadata           map[string]any `json:"metadata"`
	EnrichmentStatus   string         `json:"enrichment_status"`
	EnrichmentError    *string        `json:"enrichment_error"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
}

type DocumentElementList struct {
	Elements []DocumentElement `json:"elements"`
	Total    int               `json:"total"`
}

func documentsDeclarations() []declaration {
	return []declaration{
		enumOf(DocumentPending, DocumentProcessing, DocumentReady, DocumentFailed),
		typeOf(DocumentProgress{}),
		typeOf(Document{}),
		typeOf(GlobalDocument{}),
		typeOf(DocumentList{}),
		typeOf(GlobalDocumentList{}),
		typeOf(DocumentIDs{}),
		typeOf(DocumentStatusItem{}),
		typeOf(DocumentStatusList{}),
		typeOf(DocumentBatch{}),
		typeOf(DocumentBatchError{}),
		typeOf(DocumentBatchDelete{}),
		typeOf(DocumentBatchReprocess{}),
		typeOf(DocumentChunk{}),
		typeOf(DocumentChunkList{}),
		typeOf(DocumentElement{}),
		typeOf(DocumentElementList{}),
	}
}
