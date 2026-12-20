package api

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
)

const (
	collectionMaxName         = 128
	collectionMaxTenantField  = 64
	collectionMinChunkSize    = 64
	collectionMaxChunkSize    = 10000
	collectionMaxChunkOverlap = 5000
	collectionMaxTopK         = 200
)

var (
	collectionNamePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*$`)
	collectionErrTaken    = httpapi.ErrMessage(http.StatusConflict, "A collection with that name already exists.")
	collectionLikeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
)

type collectionDefaults struct {
	chunkSize, chunkOverlap, topK int
	strategy                      model.ChunkStrategy
	searchMode                    model.SearchMode
	rerankingModel                string
	tenantField                   *string
}

func collectionCheckInput(input model.CollectionInput) (collectionDefaults, error) {
	d := collectionDefaults{chunkSize: 512, chunkOverlap: 50, topK: 10, strategy: model.ChunkParagraph,
		searchMode: model.SearchSemantic, rerankingModel: "rerank-v3.5"}
	var invalid form.FieldErrors
	if input.Name == "" || len(input.Name) > collectionMaxName || !collectionNamePattern.MatchString(input.Name) {
		invalid.Add("name", fmt.Sprintf(
			"must start with a letter, use only letters, digits and underscores, and be at most %d characters",
			collectionMaxName))
	}
	if input.ChunkSize != nil {
		d.chunkSize = *input.ChunkSize
	}
	if d.chunkSize < collectionMinChunkSize || d.chunkSize > collectionMaxChunkSize {
		invalid.Add("chunk_size", fmt.Sprintf("must be from %d to %d", collectionMinChunkSize, collectionMaxChunkSize))
	}
	if input.ChunkOverlap != nil {
		d.chunkOverlap = *input.ChunkOverlap
	}
	switch {
	case d.chunkOverlap < 0 || d.chunkOverlap > collectionMaxChunkOverlap:
		invalid.Add("chunk_overlap", fmt.Sprintf("must be from 0 to %d", collectionMaxChunkOverlap))
	case d.chunkOverlap >= d.chunkSize:
		invalid.Add("chunk_overlap", "must be less than chunk_size")
	}
	if input.ChunkStrategy != nil {
		d.strategy = *input.ChunkStrategy
	}
	if !collectionValidStrategy(d.strategy) {
		invalid.Add("chunk_strategy", "must be paragraph or recursive")
	}
	if input.TenantField != nil {
		field := strings.TrimSpace(*input.TenantField)
		if len([]rune(field)) > collectionMaxTenantField {
			invalid.Add("tenant_field", fmt.Sprintf("must be at most %d characters", collectionMaxTenantField))
		}
		if field != "" {
			d.tenantField = &field
		}
	}
	if input.Dimension != nil && (*input.Dimension < 1 || *input.Dimension > collectionMaxDimension) {
		invalid.Add("dimension", fmt.Sprintf("must be from 1 to %d", collectionMaxDimension))
	}
	if input.EmbeddingProvider != nil && !presetIsProvider(*input.EmbeddingProvider) {
		invalid.Add("embedding_provider", "must be openai, openai_compatible, cohere or voyage")
	}
	if input.MultimodalEnrichmentEnabled && !input.MultimodalEnabled {
		invalid.Add("multimodal_enrichment_enabled", "needs multimodal_enabled")
	}
	if input.DefaultTopK != nil {
		d.topK = *input.DefaultTopK
	}
	if d.topK < 1 || d.topK > collectionMaxTopK {
		invalid.Add("default_top_k", fmt.Sprintf("must be from 1 to %d", collectionMaxTopK))
	}
	if input.DefaultSearchMode != nil {
		d.searchMode = *input.DefaultSearchMode
	}
	if !collectionValidSearchMode(d.searchMode) {
		invalid.Add("default_search_mode", "must be semantic, keyword or hybrid")
	}
	if input.RerankingModel != nil {
		d.rerankingModel = strings.TrimSpace(*input.RerankingModel)
	}
	return d, invalid.Err()
}

func collectionValidStrategy(strategy model.ChunkStrategy) bool {
	return strategy == model.ChunkParagraph || strategy == model.ChunkRecursive
}

func collectionValidSearchMode(mode model.SearchMode) bool {
	switch mode {
	case model.SearchSemantic, model.SearchKeyword, model.SearchHybrid:
		return true
	}
	return false
}

func collectionVectorTable(id uuid.UUID) string {
	return "chunks_" + strings.ReplaceAll(id.String(), "-", "")
}
