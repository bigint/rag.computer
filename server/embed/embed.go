package embed

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/core"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/urlsafe"
)

var ErrEmptyQuery = errors.New("The query is empty.")

type Service struct {
	core     *core.Core
	limiters limiters
	queries  *queryCache
	caps     sync.Map

	probeMu   sync.Mutex
	probeAt   time.Time
	probeFrom string
	probeErr  error
}

func New(c *core.Core) *Service {
	return &Service{core: c, queries: newQueryCache(queryCacheSize)}
}

func (s *Service) Policy(ctx context.Context) urlsafe.Policy {
	return urlsafe.Policy{
		Allowlist:    s.core.Settings.Strings(ctx, settings.AllowedEmbeddingBaseURLs),
		AllowPrivate: s.core.Settings.Bool(ctx, settings.AllowPrivateEmbeddingBaseURLs),
	}
}

func (s *Service) concurrency(ctx context.Context) int {
	return max(s.core.Settings.Int(ctx, settings.EmbeddingConcurrency), 1)
}

func (s *Service) connect(ctx context.Context, sp *spec, id catalog.Embedding) (*http.Client, string, error) {
	base, err := sp.base(id)
	if err != nil {
		return nil, "", err
	}
	return s.Policy(ctx).Lazy(base, 0)
}

func (s *Service) EmbedQuery(ctx context.Context, id catalog.Embedding, text string, skipCache bool) ([]float32, bool, error) {
	if text == "" {
		return nil, false, ErrEmptyQuery
	}
	ttl := time.Duration(s.core.Settings.Int(ctx, settings.QueryEmbeddingCacheTTL)) * time.Second
	useMemory := !skipCache && ttl > 0
	key := modelKey(id, inputQuery) + ":" + contentHash(text)
	if useMemory {
		if vector, ok := s.queries.get(key, time.Now()); ok && len(vector) == id.Dimension {
			return vector, true, nil
		}
	}
	vectors, hits, err := s.embed(ctx, id, []string{text}, inputQuery, !skipCache, queryRetries)
	if err != nil {
		return nil, false, err
	}
	if useMemory {
		s.queries.put(key, vectors[0], time.Now().Add(ttl))
	}
	return vectors[0], hits > 0, nil
}

func (s *Service) EmbedDocuments(ctx context.Context, id catalog.Embedding, texts []string) ([][]float32, error) {
	vectors, _, err := s.embed(ctx, id, texts, inputDocument, true, documentRetries)
	return vectors, err
}

func (s *Service) embed(ctx context.Context, id catalog.Embedding, texts []string, inputType string,
	useCache bool, policy retryPolicy) ([][]float32, int, error) {
	if len(texts) == 0 {
		return [][]float32{}, 0, nil
	}
	sp, err := specFor(id.Provider)
	if err != nil {
		return nil, 0, err
	}
	short, cut := Truncate(texts, id.Model)
	if cut > 0 {
		slog.Warn("embed: inputs over the token limit were truncated", "provider", id.Provider, "model", id.Model,
			"truncated", cut, "inputs", len(texts))
	}
	hashes := make([]string, len(short))
	byHash := map[string]string{}
	for i, text := range short {
		hashes[i] = contentHash(text)
		byHash[hashes[i]] = text
	}
	key := modelKey(id, inputType)
	useCache = useCache && s.cacheEnabled(ctx)
	have := map[string][]float32{}
	if useCache {
		unique := make([]string, 0, len(byHash))
		for hash := range byHash {
			unique = append(unique, hash)
		}
		have = s.cacheGet(ctx, key, unique, id.Dimension)
	}
	hits := len(have)
	var (
		missingHashes []string
		missingTexts  []string
	)
	for _, hash := range hashes {
		if _, ok := have[hash]; ok {
			continue
		}
		if _, queued := byHash[hash]; !queued {
			continue
		}
		missingHashes = append(missingHashes, hash)
		missingTexts = append(missingTexts, byHash[hash])
		delete(byHash, hash)
	}
	if len(missingTexts) > 0 {
		fresh, err := s.request(ctx, sp, id, missingTexts, inputType, policy)
		if err != nil {
			return nil, 0, err
		}
		made := make(map[string][]float32, len(fresh))
		for i, vector := range fresh {
			made[missingHashes[i]] = vector
			have[missingHashes[i]] = vector
		}
		if useCache {
			s.cachePut(ctx, key, made, id.Dimension)
		}
	}
	out := make([][]float32, len(hashes))
	for i, hash := range hashes {
		out[i] = have[hash]
	}
	return out, hits, nil
}
