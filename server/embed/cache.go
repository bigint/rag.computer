package embed

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"log/slog"
	"math"
	"strconv"
	"time"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/urlsafe"
	"github.com/bigint/rag.computer/server/vault"
)

const (
	cacheHitRefresh = time.Hour
	cacheChunk      = 500
)

func contentHash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

func cacheIdentity(id catalog.Embedding) string {
	base := id.BaseURL
	if root, err := urlsafe.NormalizeRoot(base); err == nil {
		base = root
	}
	sum := sha256.Sum256([]byte(base))
	return id.Provider + ":" + id.Model + ":" + strconv.Itoa(id.Dimension) + ":" + hex.EncodeToString(sum[:6])
}

func modelKey(id catalog.Embedding, inputType string) string {
	return cacheIdentity(id) + ":" + inputType
}

func packVector(vector []float32) []byte {
	out := make([]byte, 4*len(vector))
	for i, value := range vector {
		binary.LittleEndian.PutUint32(out[4*i:], math.Float32bits(value))
	}
	return out
}

func unpackVector(blob []byte, dimension int) ([]float32, error) {
	if len(blob) != 4*dimension {
		return nil, errors.New("embedding cache: stored vector has the wrong length")
	}
	out := make([]float32, dimension)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(blob[4*i:]))
	}
	return out, nil
}

func (s *Service) cacheEnabled(ctx context.Context) bool {
	return s.core.Settings.String(ctx, settings.EmbeddingCacheMode) == "encrypted"
}

func (s *Service) cacheGet(ctx context.Context, key string, hashes []string, dimension int) map[string][]float32 {
	found := map[string][]float32{}
	if len(hashes) == 0 {
		return found
	}
	rows, err := s.core.Store.Read().Query(ctx,
		"SELECT content_hash, vector_sealed FROM embedding_cache WHERE model_key = $1 AND content_hash = ANY($2) AND dimension = $3",
		key, hashes, dimension)
	if err != nil {
		slog.Warn("embed: cache lookup failed", "error", err.Error())
		return found
	}
	defer rows.Close()
	for rows.Next() {
		var (
			hash   string
			sealed []byte
		)
		if err := rows.Scan(&hash, &sealed); err != nil {
			slog.Warn("embed: cache lookup failed", "error", err.Error())
			return map[string][]float32{}
		}
		blob, err := s.core.Vault.Open(vault.BindingEmbeddingCache(key, hash), sealed)
		if err != nil {
			continue
		}
		vector, err := unpackVector(blob, dimension)
		if err != nil {
			continue
		}
		found[hash] = vector
	}
	if err := rows.Err(); err != nil {
		slog.Warn("embed: cache lookup failed", "error", err.Error())
		return map[string][]float32{}
	}
	if len(found) > 0 {
		hits := make([]string, 0, len(found))
		for hash := range found {
			hits = append(hits, hash)
		}
		now := store.Now()
		_, err := s.core.Store.WritePool().Exec(ctx,
			`UPDATE embedding_cache SET last_hit_at = $3
			WHERE model_key = $1 AND content_hash = ANY($2) AND last_hit_at < $4`,
			key, hits, now, now.Add(-cacheHitRefresh))
		if err != nil {
			slog.Warn("embed: cache refresh failed", "error", err.Error())
		}
	}
	return found
}

func (s *Service) cachePut(ctx context.Context, key string, vectors map[string][]float32, dimension int) {
	if len(vectors) == 0 {
		return
	}
	hashes := make([]string, 0, len(vectors))
	sealed := make([][]byte, 0, len(vectors))
	for hash, vector := range vectors {
		hashes = append(hashes, hash)
		sealed = append(sealed, s.core.Vault.Seal(vault.BindingEmbeddingCache(key, hash), packVector(vector)))
	}
	now := store.Now()
	for start := 0; start < len(hashes); start += cacheChunk {
		end := min(start+cacheChunk, len(hashes))
		_, err := s.core.Store.WritePool().Exec(ctx,
			`INSERT INTO embedding_cache (content_hash, model_key, vector_sealed, dimension, created_at, last_hit_at)
			SELECT h, $2, v, $3, $4, $4 FROM unnest($1::text[], $5::bytea[]) AS t(h, v)
			ON CONFLICT (content_hash, model_key) DO UPDATE
			SET vector_sealed = EXCLUDED.vector_sealed, dimension = EXCLUDED.dimension, last_hit_at = EXCLUDED.last_hit_at`,
			hashes[start:end], key, dimension, now, sealed[start:end])
		if err != nil {
			slog.Warn("embed: cache write failed", "error", err.Error())
			return
		}
	}
}

func (s *Service) PurgeCache(ctx context.Context) (int64, error) {
	tag, err := s.core.Store.WritePool().Exec(ctx, "DELETE FROM embedding_cache")
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (s *Service) purgeStale(ctx context.Context, retentionDays int) (int64, error) {
	if retentionDays <= 0 {
		return s.PurgeCache(ctx)
	}
	cutoff := store.Now().AddDate(0, 0, -retentionDays)
	tag, err := s.core.Store.WritePool().Exec(ctx, "DELETE FROM embedding_cache WHERE last_hit_at < $1", cutoff)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (s *Service) purgeToRows(ctx context.Context, maxRows int) (int64, error) {
	if maxRows <= 0 {
		return 0, nil
	}
	tag, err := s.core.Store.WritePool().Exec(ctx,
		`DELETE FROM embedding_cache WHERE (content_hash, model_key) IN (
			SELECT content_hash, model_key FROM embedding_cache
			ORDER BY last_hit_at DESC OFFSET $1
		)`, maxRows)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
