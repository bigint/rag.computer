package search

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/vault"
	"github.com/bigint/rag.computer/server/vectors"
)

const (
	cohereRerankURL     = "https://api.cohere.com/v2/rerank"
	defaultRerankModel  = "rerank-v3.5"
	rerankTimeout       = 30 * time.Second
	rerankConcurrency   = 8
	maxRerankTokens     = 4096
	maxRerankErrorBytes = 512
)

type rerankRequest struct {
	Model           string   `json:"model"`
	Query           string   `json:"query"`
	Documents       []string `json:"documents"`
	TopN            int      `json:"top_n"`
	MaxTokensPerDoc int      `json:"max_tokens_per_doc"`
}

type rerankResult struct {
	Index          int     `json:"index"`
	RelevanceScore float64 `json:"relevance_score"`
}

type rerankResponse struct {
	Results []rerankResult `json:"results"`
}

func (s *Service) maybeRerank(ctx context.Context, p plan, hits []vectors.Hit, timings *model.QueryTimings) []vectors.Hit {
	if len(hits) == 0 || !shouldRerank(p.collection, p.rerank) {
		return hits
	}
	started := time.Now()
	reranked := s.rerank(ctx, p.collection, p.query, hits)
	timings.RerankMs = milliseconds(time.Since(started))
	return reranked
}

func shouldRerank(c *catalog.Collection, override *bool) bool {
	if override != nil {
		return *override
	}
	return c.RerankingEnabled
}

func (s *Service) rerankKey(ctx context.Context, c *catalog.Collection) string {
	key, err := s.core.Vault.OpenOptional(vault.BindingCollectionRerankingKey(c.ID), c.RerankingAPIKeySealed)
	if err != nil {
		slog.Warn("open the reranking key", "collection", c.Name, "error", err.Error())
	}
	if key = strings.TrimSpace(key); key != "" {
		return key
	}
	if c.EmbeddingProvider != "cohere" && c.EmbeddingPresetID == nil {
		return ""
	}
	identity, err := catalog.EmbeddingFor(ctx, s.core, c)
	if err != nil {
		slog.Warn("open the embedding key for reranking", "collection", c.Name, "error", err.Error())
		return ""
	}
	if identity.Provider != "cohere" && c.EmbeddingProvider != "cohere" {
		return ""
	}
	return strings.TrimSpace(identity.APIKey)
}

func (s *Service) rerank(ctx context.Context, c *catalog.Collection, query string, hits []vectors.Hit) []vectors.Hit {
	if len(hits) == 0 {
		return hits
	}
	key := s.rerankKey(ctx, c)
	if key == "" {
		slog.Warn("skip reranking; no Cohere key is configured", "collection", c.Name)
		return hits
	}
	modelName := c.RerankingModel
	if modelName == "" {
		modelName = defaultRerankModel
	}
	reranked, err := s.callRerank(ctx, key, modelName, query, hits)
	if err != nil {
		slog.Error("reranking failed", "collection", c.Name, "model", modelName, "error", err.Error())
		return hits
	}
	return reranked
}

func (s *Service) callRerank(ctx context.Context, key, modelName, query string, hits []vectors.Hit) ([]vectors.Hit, error) {
	ctx, cancel := context.WithTimeout(ctx, rerankTimeout)
	defer cancel()
	select {
	case s.rerankers <- struct{}{}:
		defer func() { <-s.rerankers }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	documents := make([]string, len(hits))
	for i, hit := range hits {
		documents[i] = hit.Text
	}
	body, err := json.Marshal(rerankRequest{
		Model: modelName, Query: query, Documents: documents, TopN: len(hits), MaxTokensPerDoc: maxRerankTokens,
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.rerankURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, maxRerankErrorBytes))
		return nil, fmt.Errorf("cohere answered %d: %s", resp.StatusCode, strings.TrimSpace(string(snippet)))
	}
	var parsed rerankResponse
	if err := json.UnmarshalRead(resp.Body, &parsed); err != nil {
		return nil, fmt.Errorf("read the cohere answer: %w", err)
	}
	reranked := make([]vectors.Hit, 0, len(parsed.Results))
	for _, result := range parsed.Results {
		if result.Index < 0 || result.Index >= len(hits) {
			return nil, fmt.Errorf("cohere returned index %d for %d documents", result.Index, len(hits))
		}
		hit := hits[result.Index]
		hit.Score = math.Round(result.RelevanceScore*1e6) / 1e6
		reranked = append(reranked, hit)
	}
	return reranked, nil
}
