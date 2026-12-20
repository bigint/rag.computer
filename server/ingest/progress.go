package ingest

import (
	"context"
	"math"

	"github.com/google/uuid"

	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/store"
)

const (
	StepQueued        = "queued"
	StepProcessing    = "processing"
	StepModelLoaded   = "model_loaded"
	StepConverting    = "converting"
	StepConverted     = "converted"
	StepTextExtracted = "text_extracted"
	StepChunked       = "chunked"
	StepEmbedding     = "embedding"
	StepComplete      = "complete"
	StepFailed        = "failed"
	StepRetrying      = "retrying"
	StepCancelled     = "cancelled"
)

type Progress struct {
	DocumentID     string         `json:"document_id"`
	CollectionName string         `json:"collection_name"`
	Step           string         `json:"step"`
	Status         string         `json:"status"`
	Message        string         `json:"message"`
	Progress       float64        `json:"progress"`
	Detail         map[string]any `json:"detail"`
}

func NewProgress(documentID uuid.UUID, collectionName, step, status, message string, fraction float64,
	detail map[string]any) Progress {
	if detail == nil {
		detail = map[string]any{}
	}
	return Progress{
		DocumentID:     documentID.String(),
		CollectionName: collectionName,
		Step:           step,
		Status:         status,
		Message:        message,
		Progress:       math.Max(0, math.Min(1, fraction)),
		Detail:         detail,
	}
}

func Queued(documentID uuid.UUID, collectionName, message string) Progress {
	return NewProgress(documentID, collectionName, StepQueued, "pending", message, 0, nil)
}

type reporter struct {
	worker     *Worker
	job        *job
	collection string
	topics     []hub.Topic
}

func (r *reporter) progress(step, status, message string, fraction float64, detail map[string]any) Progress {
	return NewProgress(r.job.id, r.collection, step, status, message, fraction, detail)
}

func (r *reporter) emit(ctx context.Context, step, message string, fraction float64, detail map[string]any) error {
	err := r.worker.execOwned(ctx, r.worker.core.Store.WritePool(), r.job, "progress = $3, updated_at = $4",
		r.progress(step, "processing", message, fraction, detail), store.Now())
	if err != nil {
		return err
	}
	r.changed()
	return nil
}

func (r *reporter) changed() {
	r.worker.core.Live.Changed(r.topics...)
}
