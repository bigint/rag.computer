package api

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"net/http"
	"strings"

	"github.com/bigint/rag.computer/server/audit"
	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/vault"
)

type collectionPatch struct {
	model.CollectionUpdate
	present map[string]bool
}

func collectionReadPatch(r *http.Request) (collectionPatch, error) {
	raw, err := httpapi.ReadJSON[jsontext.Value](r)
	if err != nil {
		return collectionPatch{}, err
	}
	var patch collectionPatch
	var keys map[string]jsontext.Value
	if json.Unmarshal(raw, &patch.CollectionUpdate) != nil || json.Unmarshal(raw, &keys) != nil {
		return collectionPatch{}, httpapi.ErrUnreadable
	}
	patch.present = make(map[string]bool, len(keys))
	for key := range keys {
		patch.present[key] = true
	}
	return patch, nil
}

func collectionCheckPatch(patch collectionPatch) error {
	var invalid form.FieldErrors
	if patch.DefaultTopK != nil && (*patch.DefaultTopK < 1 || *patch.DefaultTopK > collectionMaxTopK) {
		invalid.Add("default_top_k", "must be from 1 to 200")
	}
	if patch.DefaultSearchMode != nil && !collectionValidSearchMode(*patch.DefaultSearchMode) {
		invalid.Add("default_search_mode", "must be semantic, keyword or hybrid")
	}
	if patch.ChunkStrategy != nil && !collectionValidStrategy(*patch.ChunkStrategy) {
		invalid.Add("chunk_strategy", "must be paragraph or recursive")
	}
	if patch.MultimodalEnabled != nil && !*patch.MultimodalEnabled &&
		patch.MultimodalEnrichmentEnabled != nil && *patch.MultimodalEnrichmentEnabled {
		invalid.Add("multimodal_enrichment_enabled", "needs multimodal_enabled")
	}
	if patch.present["embedding_api_key"] && patch.EmbeddingAPIKey != nil && strings.TrimSpace(*patch.EmbeddingAPIKey) == "" {
		invalid.Add("embedding_api_key", "can't be blank")
	}
	return invalid.Err()
}

type collectionKeySwitch struct {
	key      string
	detach   bool
	provider string
	model    string
	baseURL  *string
}

func (s *AppState) collectionPlanKey(ctx context.Context, c *catalog.Collection, patch collectionPatch) (*collectionKeySwitch, error) {
	if !patch.present["embedding_api_key"] || patch.EmbeddingAPIKey == nil {
		return nil, nil
	}
	plan := &collectionKeySwitch{key: strings.TrimSpace(*patch.EmbeddingAPIKey), provider: c.EmbeddingProvider,
		model: c.EmbeddingModel, baseURL: c.EmbeddingBaseURL}
	if c.EmbeddingPresetID != nil {
		plan.detach = true
		preset, err := presetLoad(ctx, s.Core.Store.Read(), *c.EmbeddingPresetID)
		if err == nil {
			plan.provider, plan.model = preset.Provider, preset.Model
			if plan.baseURL == nil {
				plan.baseURL = preset.BaseURL
			}
		} else if !errors.Is(err, presetErrMissing) {
			return nil, err
		}
	}
	if err := s.Embed.Verify(ctx, plan.provider, plan.model, plan.key, presetTextOf(plan.baseURL)); err != nil {
		return nil, collectionRejectedKey(err)
	}
	return plan, nil
}

func collectionApplyPatch(c *catalog.Collection, patch collectionPatch, plan *collectionKeySwitch, v *vault.Vault) []string {
	fields := []string{}
	if patch.Description != nil {
		c.Description = *patch.Description
		fields = append(fields, "description")
	}
	if patch.Metadata != nil {
		c.Metadata = patch.Metadata
		fields = append(fields, "metadata")
	}
	if patch.present["embedding_api_key"] {
		if plan == nil {
			c.EmbeddingAPIKeySealed = nil
		} else {
			c.EmbeddingAPIKeySealed = v.SealString(vault.BindingCollectionEmbeddingKey(c.ID), plan.key)
			c.EmbeddingProvider, c.EmbeddingModel, c.EmbeddingBaseURL = plan.provider, plan.model, plan.baseURL
			if plan.detach {
				c.EmbeddingPresetID = nil
				fields = append(fields, "embedding_preset_id")
			}
		}
		fields = append(fields, "embedding_api_key")
	}
	if patch.RerankingEnabled != nil {
		c.RerankingEnabled = *patch.RerankingEnabled
		fields = append(fields, "reranking_enabled")
	}
	if patch.RerankingModel != nil {
		c.RerankingModel = strings.TrimSpace(*patch.RerankingModel)
		fields = append(fields, "reranking_model")
	}
	if patch.present["reranking_api_key"] {
		c.RerankingAPIKeySealed = v.SealOptional(vault.BindingCollectionRerankingKey(c.ID),
			strings.TrimSpace(presetTextOf(patch.RerankingAPIKey)))
		fields = append(fields, "reranking_api_key")
	}
	if patch.MultimodalEnabled != nil {
		c.MultimodalEnabled = *patch.MultimodalEnabled
		fields = append(fields, "multimodal_enabled")
		if !c.MultimodalEnabled && c.MultimodalEnrichmentEnabled {
			c.MultimodalEnrichmentEnabled = false
			fields = append(fields, "multimodal_enrichment_enabled")
		}
	}
	if patch.MultimodalEnrichmentEnabled != nil {
		if *patch.MultimodalEnrichmentEnabled && !c.MultimodalEnabled {
			c.MultimodalEnabled = true
			fields = append(fields, "multimodal_enabled")
		}
		c.MultimodalEnrichmentEnabled = *patch.MultimodalEnrichmentEnabled
		fields = append(fields, "multimodal_enrichment_enabled")
	}
	if patch.DefaultTopK != nil {
		c.DefaultTopK = *patch.DefaultTopK
		fields = append(fields, "default_top_k")
	}
	if patch.DefaultMinScore != nil {
		c.DefaultMinScore = patch.DefaultMinScore
		fields = append(fields, "default_min_score")
	}
	if patch.DefaultSearchMode != nil {
		c.DefaultSearchMode = string(*patch.DefaultSearchMode)
		fields = append(fields, "default_search_mode")
	}
	if patch.ChunkStrategy != nil {
		c.ChunkStrategy = string(*patch.ChunkStrategy)
		fields = append(fields, "chunk_strategy")
	}
	if patch.MetadataSchema != nil {
		c.MetadataSchema = patch.MetadataSchema
		fields = append(fields, "metadata_schema")
	}
	return fields
}

func (s *AppState) handleUpdateCollection(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := requireScope(r, "collection:write")
	if err != nil {
		return err
	}
	if err := forbidPinned(p); err != nil {
		return err
	}
	name := r.PathValue("name")
	if err := enforceCollectionPin(p, name); err != nil {
		return err
	}
	patch, err := collectionReadPatch(r)
	if err != nil {
		return err
	}
	if err := collectionCheckPatch(patch); err != nil {
		return err
	}
	current, err := collectionLoad(ctx, s.Core.Store.Read(), name)
	if err != nil {
		return err
	}
	plan, err := s.collectionPlanKey(ctx, current, patch)
	if err != nil {
		return err
	}

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	c, err := collectionLock(ctx, tx, name)
	if err != nil {
		return err
	}
	if c.EmbeddingPresetID == nil && plan != nil && plan.detach {
		plan.detach = false
	}
	fields := collectionApplyPatch(c, patch, plan, s.Core.Vault)
	updated, err := catalog.Scan(tx.QueryRow(ctx,
		`UPDATE collections SET description = $2, metadata = $3, embedding_api_key_sealed = $4,
                embedding_provider = $5, embedding_model = $6, embedding_base_url = $7, embedding_preset_id = $8,
                reranking_enabled = $9, reranking_model = $10, reranking_api_key_sealed = $11, multimodal_enabled = $12,
                multimodal_enrichment_enabled = $13, default_top_k = $14, default_min_score = $15,
                default_search_mode = $16, chunk_strategy = $17, metadata_schema = $18, updated_at = $19
         WHERE id = $1 RETURNING `+catalog.Columns,
		c.ID, c.Description, c.Metadata, c.EmbeddingAPIKeySealed, c.EmbeddingProvider, c.EmbeddingModel,
		c.EmbeddingBaseURL, c.EmbeddingPresetID, c.RerankingEnabled, c.RerankingModel, c.RerankingAPIKeySealed,
		c.MultimodalEnabled, c.MultimodalEnrichmentEnabled, c.DefaultTopK, c.DefaultMinScore, c.DefaultSearchMode,
		c.ChunkStrategy, c.MetadataSchema, store.Now()))
	if err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "collection.update", "collection", c.ID.String(),
		map[string]any{"name": name, "fields": fields})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.collectionChanged(c.ID)
	s.collectionEmit(ctx, "collection.updated", updated.Name, map[string]any{
		"collection_id": c.ID.String(), "name": updated.Name, "fields": fields,
	})
	return httpapi.WriteJSON(w, http.StatusOK, collectionView(updated))
}
