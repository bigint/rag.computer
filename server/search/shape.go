package search

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"math"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/vectors"
)

var internalMetadataKeys = []string{"char_start", "char_end", "page_no", "multimodal_elements", "content_kinds"}

type shapedHits struct {
	collection *catalog.Collection
	hits       []vectors.Hit
	multimodal bool
}

func sortByScore[T any](items []T, score func(T) float64) {
	slices.SortStableFunc(items, func(a, b T) int {
		sa, sb := score(a), score(b)
		switch {
		case sa > sb:
			return -1
		case sa < sb:
			return 1
		}
		return 0
	})
}

func (s *Service) shape(ctx context.Context, groups []shapedHits, tagCollection bool) ([]model.QueryResult, error) {
	ids := map[uuid.UUID]struct{}{}
	for _, group := range groups {
		for _, hit := range group.hits {
			if id, ok := documentUUID(hit.DocumentID); ok {
				ids[id] = struct{}{}
			}
		}
	}
	names, err := s.filenames(ctx, ids)
	if err != nil {
		return nil, err
	}
	results := []model.QueryResult{}
	for _, group := range groups {
		for _, hit := range group.hits {
			result := toResult(hit, group.multimodal)
			if result.DocumentID != nil {
				if name, ok := names[*result.DocumentID]; ok {
					result.DocumentFilename = &name
				}
			}
			if result.DocumentFilename == nil {
				if name, ok := hit.Metadata["document_filename"].(string); ok && name != "" {
					result.DocumentFilename = &name
				}
			}
			if tagCollection {
				name := group.collection.Name
				result.Collection = &name
			}
			results = append(results, result)
		}
	}
	return results, nil
}

func documentUUID(raw *string) (uuid.UUID, bool) {
	if raw == nil || *raw == "" {
		return uuid.UUID{}, false
	}
	id, err := uuid.Parse(*raw)
	return id, err == nil
}

func (s *Service) filenames(ctx context.Context, ids map[uuid.UUID]struct{}) (map[uuid.UUID]string, error) {
	names := map[uuid.UUID]string{}
	if len(ids) == 0 {
		return names, nil
	}
	list := make([]uuid.UUID, 0, len(ids))
	for id := range ids {
		list = append(list, id)
	}
	rows, err := s.core.Store.Read().Query(ctx, "SELECT id, filename FROM documents WHERE id = ANY($1::uuid[])", list)
	if err != nil {
		return nil, fmt.Errorf("look up document names: %w", err)
	}
	type named struct {
		ID       uuid.UUID
		Filename string
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[named])
	if err != nil {
		return nil, fmt.Errorf("look up document names: %w", err)
	}
	for _, row := range found {
		names[row.ID] = row.Filename
	}
	return names, nil
}

func toResult(hit vectors.Hit, multimodal bool) model.QueryResult {
	result := model.QueryResult{
		ID:                 hit.ID,
		Text:               hit.Text,
		Score:              hit.Score,
		ChunkIndex:         hit.ChunkIndex,
		PageNo:             wholeNumber(hit.Metadata["page_no"]),
		CharStart:          wholeNumber(hit.Metadata["char_start"]),
		CharEnd:            wholeNumber(hit.Metadata["char_end"]),
		MultimodalElements: []model.MultimodalElementRef{},
		Metadata:           publicMetadata(hit.Metadata),
	}
	if id, ok := documentUUID(hit.DocumentID); ok {
		result.DocumentID = &id
	}
	if multimodal {
		result.MultimodalElements = elementRefs(hit.Metadata["multimodal_elements"])
	}
	return result
}

func publicMetadata(metadata map[string]any) map[string]any {
	public := make(map[string]any, len(metadata))
	for key, value := range metadata {
		if !slices.Contains(internalMetadataKeys, key) {
			public[key] = value
		}
	}
	return public
}

func wholeNumber(v any) *int {
	var n float64
	switch value := v.(type) {
	case float64:
		n = value
	case int:
		return &value
	case int64:
		i := int(value)
		return &i
	default:
		return nil
	}
	if math.IsNaN(n) || math.IsInf(n, 0) || n != math.Trunc(n) {
		return nil
	}
	i := int(n)
	return &i
}

func elementRefs(raw any) []model.MultimodalElementRef {
	refs := []model.MultimodalElementRef{}
	if raw == nil {
		return refs
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return refs
	}
	if err := json.Unmarshal(encoded, &refs); err != nil {
		return []model.MultimodalElementRef{}
	}
	return refs
}
