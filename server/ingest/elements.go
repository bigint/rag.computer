package ingest

import (
	"context"
	"fmt"
	"math"
	"strconv"

	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/convert"
	"github.com/bigint/rag.computer/server/store"
)

var enrichableKinds = map[string]bool{"image": true, "table": true, "equation": true}

func enrichmentStatus(kind string, enabled bool) string {
	if enabled && enrichableKinds[kind] {
		return "pending"
	}
	return "not_requested"
}

func (w *Worker) replaceElements(ctx context.Context, j *job, col *catalog.Collection, elements []convert.Element) (int, error) {
	tx, err := w.core.Store.Write(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	now := store.Now()
	if err := w.execOwned(ctx, tx, j, "updated_at = $3", now); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, "DELETE FROM document_elements WHERE document_id = $1", j.id); err != nil {
		return 0, fmt.Errorf("clear document elements: %w", err)
	}
	pending := 0
	batch := &pgx.Batch{}
	for _, element := range elements {
		status := enrichmentStatus(element.Kind, col.MultimodalEnrichmentEnabled)
		if status == "pending" {
			pending++
		}
		var charStart, charEnd *int
		if element.Located {
			charStart, charEnd = &element.CharStart, &element.CharEnd
		}
		metadata := element.Metadata
		if metadata == nil {
			metadata = map[string]any{}
		}
		batch.Queue(`INSERT INTO document_elements (document_id, collection_id, element_index, kind, text, caption,
    page_no, bbox, char_start, char_end, surrounding_context, metadata, enrichment_status, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $14)`,
			j.id, col.ID, element.Index, element.Kind, truncateRunes(element.Text, convert.ElementTextLimit),
			optional(element.Caption), element.Page, element.BBox, charStart, charEnd, optional(element.Context),
			metadata, status, now)
	}
	if batch.Len() > 0 {
		if err := tx.SendBatch(ctx, batch).Close(); err != nil {
			return 0, fmt.Errorf("store document elements: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return pending, nil
}

func optional(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}

func roundTo(value float64, places int) float64 {
	scale := math.Pow(10, float64(places))
	return math.Round(value*scale) / scale
}

func groupDigits(n int) string {
	text := strconv.Itoa(n)
	sign := ""
	if n < 0 {
		sign, text = "-", text[1:]
	}
	for i := len(text) - 3; i > 0; i -= 3 {
		text = text[:i] + "," + text[i:]
	}
	return sign + text
}
