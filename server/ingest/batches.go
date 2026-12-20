package ingest

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/chunk"
	"github.com/bigint/rag.computer/server/convert"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/vectors"
)

const insertAttempts = 3

type span struct {
	number int
	start  int
	end    int
}

func spans(total, size int) []span {
	size = max(size, 1)
	var out []span
	for start := 0; start < total; start += size {
		out = append(out, span{number: start/size + 1, start: start, end: min(start+size, total)})
	}
	return out
}

func (w *Worker) embedAndInsert(ctx context.Context, r *reporter, col *catalog.Collection, identity catalog.Embedding,
	pieces []chunk.Piece, elements []convert.Element) (int, error) {
	batches := spans(len(pieces), w.core.Settings.Int(ctx, settings.IngestionBatchSize))
	limit := max(w.core.Settings.Int(ctx, settings.EmbeddingConcurrency), 1)

	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	var (
		running  sync.WaitGroup
		mu       sync.Mutex
		done     int
		inserted int
		failure  error
		slots    = make(chan struct{}, limit)
	)
	fail := func(err error) {
		mu.Lock()
		if failure == nil {
			failure = err
		}
		mu.Unlock()
		stop(err)
	}
	for _, b := range batches {
		select {
		case slots <- struct{}{}:
		case <-ctx.Done():
		}
		if ctx.Err() != nil {
			break
		}
		running.Go(func() {
			defer func() { <-slots }()
			started := time.Now()
			count, err := w.batch(ctx, r.job, col, identity, pieces, elements, b)
			if err != nil {
				fail(err)
				return
			}
			mu.Lock()
			defer mu.Unlock()
			done++
			inserted += count
			if err := r.emit(ctx, StepEmbedding,
				fmt.Sprintf("Batch %d/%d — %d vectors", done, len(batches), inserted),
				0.45+0.45*float64(done)/float64(len(batches)),
				map[string]any{"batch": done, "total_batches": len(batches), "inserted": inserted,
					"embed_time": roundTo(time.Since(started).Seconds(), 2)}); err != nil && failure == nil {
				failure = err
				stop(err)
			}
		})
	}
	running.Wait()
	if failure != nil {
		return 0, failure
	}
	if err := context.Cause(ctx); err != nil {
		return 0, err
	}
	return inserted, nil
}

func (w *Worker) batch(ctx context.Context, j *job, col *catalog.Collection, identity catalog.Embedding,
	pieces []chunk.Piece, elements []convert.Element, b span) (int, error) {
	part := pieces[b.start:b.end]
	texts := make([]string, len(part))
	for i, piece := range part {
		texts[i] = piece.Text
	}
	embeddings, err := w.embed.EmbedDocuments(ctx, identity, texts)
	if err != nil {
		return 0, err
	}
	if len(embeddings) != len(part) {
		return 0, permanent("The embedding provider returned a different number of vectors than inputs.", nil)
	}
	documentID := j.idText()
	metadata := chunkMetadata(part, b.start, documentID, elements, j.metadata)
	rows := make([]vectors.Chunk, len(part))
	ids := make([]string, len(part))
	for i, piece := range part {
		ids[i] = fmt.Sprintf("%s_%d", documentID, b.start+i)
		rows[i] = vectors.Chunk{
			ID:         ids[i],
			DocumentID: &documentID,
			ChunkIndex: b.start + i,
			Text:       piece.Text,
			Metadata:   metadata[i],
			Embedding:  embeddings[i],
		}
	}
	db := w.core.Store.WritePool()
	for attempt := 1; ; attempt++ {
		err := w.vectors.Insert(ctx, db, col, rows)
		if err == nil {
			return len(rows), nil
		}
		if store.IsForeignKey(err) {
			return 0, errCancelled
		}
		if isPermanent(err) || ctx.Err() != nil || attempt >= insertAttempts {
			return 0, err
		}
		if _, cleanup := w.vectors.DeleteIDs(context.WithoutCancel(ctx), db, col, ids); cleanup != nil {
			slog.Warn("ingest: couldn't clear a batch before retrying", "document_id", documentID,
				"error", cleanup.Error())
		}
		delay := time.Duration(1<<attempt) * time.Second
		slog.Warn("ingest: inserting a batch failed, retrying", "document_id", documentID, "batch", b.number,
			"attempt", attempt, "error", err.Error(), "retrying_in", delay.String())
		if !sleep(ctx, delay) {
			return 0, errors.Join(err, ctx.Err())
		}
	}
}

var internalMetadataKeys = map[string]bool{
	"char_start": true, "char_end": true, "page_no": true, "multimodal_elements": true, "content_kinds": true,
}

func chunkMetadata(pieces []chunk.Piece, first int, documentID string, elements []convert.Element,
	documentMetadata map[string]any) []map[string]any {
	items := chunk.PieceMetadata(pieces, first, documentID, elements)
	for i, item := range items {
		if page, ok := pageFor(elements, pieces[i]); ok {
			item["page_no"] = page
		}
		for key, value := range documentMetadata {
			if internalMetadataKeys[key] {
				continue
			}
			item[key] = value
		}
	}
	return items
}

func pageFor(elements []convert.Element, piece chunk.Piece) (int, bool) {
	for _, element := range elements {
		if element.Page == nil || !element.Located {
			continue
		}
		if element.CharStart < piece.CharEnd && element.CharEnd > piece.CharStart {
			return *element.Page, true
		}
	}
	return 0, false
}
