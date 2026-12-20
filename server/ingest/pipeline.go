package ingest

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"unicode/utf8"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/chunk"
	"github.com/bigint/rag.computer/server/convert"
	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/storage"
)

type outcome struct {
	chunks   int
	expected int
	tokens   int
	elements int
	enrich   int
	elapsed  time.Duration
}

func (w *Worker) process(parent context.Context, j *job) {
	started := time.Now()
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)
	r := &reporter{worker: w, job: j,
		topics: []hub.Topic{hub.TopicDocument(j.id), hub.TopicCollection(j.collectionID)}}
	r.changed()

	var renewing = make(chan struct{})
	go func() {
		defer close(renewing)
		w.renew(ctx, j, cancel)
	}()

	col, result, err := w.ingest(ctx, r)
	cancel(nil)
	<-renewing
	if err == nil {
		result.elapsed = time.Since(started)
	}
	if err != nil && errors.Is(context.Cause(ctx), errCancelled) {
		err = errCancelled
	}
	w.finish(parent, r, col, result, err)
}

func (w *Worker) ingest(ctx context.Context, r *reporter) (*catalog.Collection, outcome, error) {
	j := r.job
	col, err := catalog.ByID(ctx, w.core.Store.Read(), j.collectionID)
	if errors.Is(err, catalog.ErrNotFound) {
		return nil, outcome{}, errCancelled
	}
	if err != nil {
		return nil, outcome{}, err
	}
	r.collection = col.Name
	if err := r.emit(ctx, StepQueued, "Starting ingestion", 0, map[string]any{
		"attempt": j.attempt, "max_attempts": MaxAttempts,
	}); err != nil {
		return col, outcome{}, err
	}
	if err := r.emit(ctx, StepProcessing, "Preparing document", 0.05, nil); err != nil {
		return col, outcome{}, err
	}

	identity, err := catalog.EmbeddingFor(ctx, w.core, col)
	if err != nil {
		return col, outcome{}, permanent("This collection's embedding settings can't be loaded.", err)
	}
	if err := r.emit(ctx, StepModelLoaded, "Loaded "+identity.Model, 0.10, map[string]any{
		"provider": identity.Provider, "model": identity.Model,
	}); err != nil {
		return col, outcome{}, err
	}

	converted, err := w.convert(ctx, r, col)
	if err != nil {
		return col, outcome{}, err
	}

	pending, err := w.replaceElements(ctx, j, col, converted.Elements)
	if err != nil {
		return col, outcome{}, err
	}

	pieces := chunk.Split(converted.Text, chunk.Strategy(col.ChunkStrategy), col.ChunkSize, col.ChunkOverlap)
	if len(pieces) == 0 {
		return col, outcome{}, permanent("Document produced no chunks.", nil)
	}
	if err := r.emit(ctx, StepChunked, fmt.Sprintf("Split into %d chunks", len(pieces)), 0.45, map[string]any{
		"chunks": len(pieces), "chunk_size": col.ChunkSize,
	}); err != nil {
		return col, outcome{}, err
	}

	inserted, err := w.embedAndInsert(ctx, r, col, identity, pieces, converted.Elements)
	if err != nil {
		return col, outcome{}, err
	}
	return col, outcome{
		chunks:   inserted,
		expected: len(pieces),
		tokens:   utf8.RuneCountInString(converted.Text) / 4,
		elements: len(converted.Elements),
		enrich:   pending,
	}, nil
}

func includesElements(col *catalog.Collection) bool {
	return col.MultimodalEnabled || col.MultimodalEnrichmentEnabled
}

func stagedKey(j *job) string {
	if j.filePath != "" {
		return j.filePath
	}
	return storage.Key(j.collectionID.String(), j.idText(), convert.Extension(j.filename))
}

func (w *Worker) convert(ctx context.Context, r *reporter, col *catalog.Collection) (convert.Result, error) {
	if err := r.emit(ctx, StepConverting, "Parsing document", 0.15, nil); err != nil {
		return convert.Result{}, err
	}
	path, release, err := w.core.Storage.LocalPath(ctx, stagedKey(r.job))
	defer release()
	if errors.Is(err, storage.ErrNotFound) {
		return convert.Result{}, permanent("The uploaded file is no longer staged.", err)
	}
	if err != nil {
		return convert.Result{}, err
	}
	result, err := w.converter.Convert(ctx, path, r.job.filename, convert.Options{Multimodal: includesElements(col)})
	if err != nil {
		return convert.Result{}, err
	}
	if !includesElements(col) {
		result.Elements = nil
	}
	for _, warning := range result.Warnings {
		slog.Debug("ingest: conversion warning", "document_id", r.job.idText(), "warning", warning)
	}
	seconds := roundTo(result.Elapsed.Seconds(), 2)
	if err := r.emit(ctx, StepConverted, fmt.Sprintf("Parsed in %.1fs", result.Elapsed.Seconds()), 0.35,
		map[string]any{"elapsed": seconds, "method": result.Method}); err != nil {
		return convert.Result{}, err
	}
	chars := utf8.RuneCountInString(result.Text)
	if err := r.emit(ctx, StepTextExtracted, "Extracted "+groupDigits(chars)+" characters", 0.40,
		map[string]any{"chars": chars}); err != nil {
		return convert.Result{}, err
	}
	return result, nil
}
