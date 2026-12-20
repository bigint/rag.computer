package api

import (
	"context"
	"errors"
	"log/slog"

	"github.com/google/uuid"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/storage"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/vectors"
)

func collectionView(c *catalog.Collection) model.Collection {
	metadata := c.Metadata
	if metadata == nil {
		metadata = map[string]any{}
	}
	return model.Collection{
		ID:                          c.ID,
		Name:                        c.Name,
		Description:                 c.Description,
		EmbeddingProvider:           model.EmbeddingProvider(c.EmbeddingProvider),
		EmbeddingModel:              c.EmbeddingModel,
		Dimension:                   c.Dimension,
		ChunkSize:                   c.ChunkSize,
		ChunkOverlap:                c.ChunkOverlap,
		ChunkStrategy:               model.ChunkStrategy(c.ChunkStrategy),
		TenantField:                 c.TenantField,
		HasMetadataSchema:           len(c.MetadataSchema) > 0,
		DocumentCount:               c.DocumentCount,
		HasAPIKey:                   len(c.EmbeddingAPIKeySealed) > 0 || c.EmbeddingPresetID != nil,
		EmbeddingPresetID:           c.EmbeddingPresetID,
		RerankingEnabled:            c.RerankingEnabled,
		RerankingModel:              c.RerankingModel,
		HasRerankingAPIKey:          len(c.RerankingAPIKeySealed) > 0,
		MultimodalEnabled:           c.MultimodalEnabled,
		MultimodalEnrichmentEnabled: c.MultimodalEnrichmentEnabled,
		DefaultTopK:                 c.DefaultTopK,
		DefaultMinScore:             c.DefaultMinScore,
		DefaultSearchMode:           model.SearchMode(c.DefaultSearchMode),
		VectorIndex:                 model.VectorIndex(vectors.IndexKind(c.Dimension)),
		Metadata:                    metadata,
		CreatedAt:                   c.CreatedAt,
		UpdatedAt:                   c.UpdatedAt,
	}
}

func collectionLoad(ctx context.Context, db store.DB, name string) (*catalog.Collection, error) {
	c, err := catalog.ByName(ctx, db, name)
	if errors.Is(err, catalog.ErrNotFound) {
		return nil, errNoCollection
	}
	return c, err
}

func collectionLock(ctx context.Context, tx store.Tx, name string) (*catalog.Collection, error) {
	c, err := catalog.ByNameForUpdate(ctx, tx, name)
	if errors.Is(err, catalog.ErrNotFound) {
		return nil, errNoCollection
	}
	return c, err
}

func (s *AppState) collectionChanged(id uuid.UUID) {
	s.Core.Live.Changed(hub.TopicCollections, hub.TopicCollection(id))
}

func (s *AppState) collectionEmit(ctx context.Context, event string, name string, data map[string]any) {
	err := s.Webhooks.Emit(context.WithoutCancel(ctx), s.Core.Store.WritePool(), event, name, data)
	if err != nil {
		slog.Warn("couldn't queue a webhook event", "event", event, "collection", name, "error", err.Error())
	}
}

func (s *AppState) collectionRemoveStaged(ctx context.Context, id uuid.UUID) {
	err := s.Core.Storage.DeletePrefix(context.WithoutCancel(ctx), storage.CollectionPrefix(id.String()))
	if err != nil {
		slog.Warn("couldn't remove a collection's staged files", "collection_id", id.String(), "error", err.Error())
	}
}
