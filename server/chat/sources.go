package chat

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"maps"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/model"
)

const (
	metadataSourceChars = 2000
	elementRefTextChars = 1200
)

var (
	dashedIDPattern  = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)
	compactIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{32}`)
)

type documentRow struct {
	ID       uuid.UUID
	Filename string
	FileType string
	Status   string
	Metadata map[string]any
}

func (s *Service) chatSources(ctx context.Context, c *catalog.Collection, message string, filters map[string]any,
	results []model.QueryResult) ([]model.ChatSource, error) {
	sources, err := s.resultSources(ctx, c, results)
	if err != nil {
		return nil, err
	}
	seen := map[uuid.UUID]bool{}
	for _, result := range results {
		if result.DocumentID != nil {
			seen[*result.DocumentID] = true
		}
	}
	var wanted []uuid.UUID
	for _, id := range documentIDsIn(message) {
		if !seen[id] {
			wanted = append(wanted, id)
		}
	}
	if len(wanted) == 0 {
		return sources, nil
	}
	documents, err := s.documents(ctx, c, wanted)
	if err != nil {
		return nil, err
	}
	exact := []model.ChatSource{}
	for _, id := range wanted {
		document, ok := documents[id]
		if ok && metadataMatches(document.Metadata, filters) {
			exact = append(exact, documentSource(document))
		}
	}
	return append(exact, sources...), nil
}

func (s *Service) resultSources(ctx context.Context, c *catalog.Collection, results []model.QueryResult) ([]model.ChatSource, error) {
	sources := []model.ChatSource{}
	if len(results) == 0 {
		return sources, nil
	}
	ids := make([]uuid.UUID, 0, len(results))
	for _, result := range results {
		if result.DocumentID != nil {
			ids = append(ids, *result.DocumentID)
		}
	}
	documents, err := s.documents(ctx, c, ids)
	if err != nil {
		return nil, err
	}
	elements, err := s.hydratedElements(ctx, c, results)
	if err != nil {
		return nil, err
	}
	for _, result := range results {
		chunkIndex := result.ChunkIndex
		source := model.ChatSource{
			ID:                 result.ID,
			Text:               result.Text,
			Score:              result.Score,
			ChunkIndex:         &chunkIndex,
			PageNo:             result.PageNo,
			CharStart:          result.CharStart,
			CharEnd:            result.CharEnd,
			MultimodalElements: elements[result.ID],
			Metadata:           maps.Clone(result.Metadata),
		}
		if source.MultimodalElements == nil {
			source.MultimodalElements = []model.ChatElementRef{}
		}
		if source.Metadata == nil {
			source.Metadata = map[string]any{}
		}
		if result.DocumentID != nil {
			id := result.DocumentID.String()
			source.DocumentID = &id
			if document, ok := documents[*result.DocumentID]; ok {
				filename := document.Filename
				source.DocumentFilename = &filename
				if len(document.Metadata) > 0 {
					source.Metadata["document_metadata"] = document.Metadata
				}
			}
		}
		sources = append(sources, source)
	}
	return sources, nil
}

func (s *Service) documents(ctx context.Context, c *catalog.Collection, ids []uuid.UUID) (map[uuid.UUID]documentRow, error) {
	found := map[uuid.UUID]documentRow{}
	if len(ids) == 0 {
		return found, nil
	}
	rows, err := s.core.Store.Read().Query(ctx,
		`SELECT id, filename, file_type, status, metadata FROM documents
         WHERE collection_id = $1 AND id = ANY($2::uuid[])`, c.ID, ids)
	if err != nil {
		return nil, fmt.Errorf("look up chat source documents: %w", err)
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[documentRow])
	if err != nil {
		return nil, fmt.Errorf("look up chat source documents: %w", err)
	}
	for _, row := range list {
		found[row.ID] = row
	}
	return found, nil
}

func documentSource(document documentRow) model.ChatSource {
	metadata := maps.Clone(document.Metadata)
	if metadata == nil {
		metadata = map[string]any{}
	}
	fileType := document.FileType
	if fileType == "" {
		fileType = "unknown"
	}
	lines := []string{
		"Document ID: " + document.ID.String(),
		"Document filename/title: " + document.Filename,
		"File type: " + fileType,
		"Status: " + document.Status,
	}
	if len(metadata) > 0 {
		lines = append(lines, "Metadata: "+truncateRunes(pythonJSON(metadata), metadataSourceChars))
	}
	id := document.ID.String()
	filename := document.Filename
	return model.ChatSource{
		ID:                 id + ":metadata",
		Text:               strings.Join(lines, "\n"),
		Score:              1.0,
		DocumentID:         &id,
		DocumentFilename:   &filename,
		MultimodalElements: []model.ChatElementRef{},
		Metadata:           metadata,
	}
}

func documentIDsIn(message string) []uuid.UUID {
	var found []uuid.UUID
	seen := map[uuid.UUID]bool{}
	for i := 0; i < len(message); i++ {
		if !isHex(message[i]) || (i > 0 && isHex(message[i-1])) {
			continue
		}
		rest := message[i:]
		for _, pattern := range []*regexp.Regexp{dashedIDPattern, compactIDPattern} {
			match := pattern.FindString(rest)
			if match == "" || (len(match) < len(rest) && isHex(rest[len(match)])) {
				continue
			}
			if id, err := uuid.Parse(match); err == nil && !seen[id] {
				seen[id] = true
				found = append(found, id)
			}
			i += len(match) - 1
			break
		}
	}
	return found
}

func isHex(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

type elementKey struct {
	document uuid.UUID
	index    int
}

type storedRef struct {
	ElementIndex *int `json:"element_index"`
}

func (s *Service) hydratedElements(ctx context.Context, c *catalog.Collection, results []model.QueryResult) (map[string][]model.ChatElementRef, error) {
	hydrated := map[string][]model.ChatElementRef{}
	if !c.MultimodalEnabled && !c.MultimodalEnrichmentEnabled {
		return hydrated, nil
	}
	ids := make([]string, 0, len(results))
	documentOf := map[string]uuid.UUID{}
	for _, result := range results {
		if result.DocumentID != nil {
			ids = append(ids, result.ID)
			documentOf[result.ID] = *result.DocumentID
		}
	}
	if len(ids) == 0 {
		return hydrated, nil
	}
	chunks, err := s.vectors.Fetch(ctx, c, ids)
	if err != nil {
		return nil, fmt.Errorf("read chat source chunks: %w", err)
	}
	byResult := map[string][]elementKey{}
	var documents []uuid.UUID
	var indexes []int32
	for _, chunk := range chunks {
		document, ok := documentOf[chunk.ID]
		if !ok {
			continue
		}
		for _, index := range refIndexes(chunk.Metadata["multimodal_elements"]) {
			key := elementKey{document: document, index: index}
			byResult[chunk.ID] = append(byResult[chunk.ID], key)
			documents = append(documents, document)
			indexes = append(indexes, int32(index))
		}
	}
	if len(documents) == 0 {
		return hydrated, nil
	}
	rows, err := s.core.Store.Read().Query(ctx,
		`SELECT e.document_id, e.element_index, e.kind, e.text, e.summary, e.caption, e.asset_path,
                e.page_no, e.bbox, e.metadata
         FROM document_elements e
         JOIN unnest($2::uuid[], $3::int[]) AS wanted (document_id, element_index)
           ON wanted.document_id = e.document_id AND wanted.element_index = e.element_index
         WHERE e.collection_id = $1`, c.ID, documents, indexes)
	if err != nil {
		return nil, fmt.Errorf("read chat source elements: %w", err)
	}
	defer rows.Close()
	found := map[elementKey]model.ChatElementRef{}
	for rows.Next() {
		var (
			document uuid.UUID
			ref      model.ChatElementRef
		)
		if err := rows.Scan(&document, &ref.ElementIndex, &ref.Kind, &ref.Text, &ref.Summary, &ref.Caption,
			&ref.AssetPath, &ref.PageNo, &ref.BBox, &ref.Metadata); err != nil {
			return nil, fmt.Errorf("read chat source elements: %w", err)
		}
		id := document.String()
		ref.DocumentID = &id
		if ref.Summary != nil && *ref.Summary != "" {
			ref.Text = *ref.Summary
		}
		ref.Text = truncateRunes(ref.Text, elementRefTextChars)
		if ref.Metadata == nil {
			ref.Metadata = map[string]any{}
		}
		found[elementKey{document: document, index: ref.ElementIndex}] = ref
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read chat source elements: %w", err)
	}
	for resultID, keys := range byResult {
		refs := []model.ChatElementRef{}
		for _, key := range keys {
			if ref, ok := found[key]; ok {
				refs = append(refs, ref)
			}
		}
		hydrated[resultID] = refs
	}
	return hydrated, nil
}

func refIndexes(raw any) []int {
	if raw == nil {
		return nil
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var refs []storedRef
	if err := json.Unmarshal(encoded, &refs); err != nil {
		return nil
	}
	var indexes []int
	for _, ref := range refs {
		if ref.ElementIndex != nil {
			indexes = append(indexes, *ref.ElementIndex)
		}
	}
	return indexes
}
