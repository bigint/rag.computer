package chunk

import (
	"maps"
	"slices"

	"github.com/bigint/rag.computer/server/convert"
)

const (
	MaxElementRefs   = 8
	ElementRefLimit  = 1200
	elementRefsField = "multimodal_elements"
	contentKindField = "content_kinds"
)

type ElementRef struct {
	DocumentID   string         `json:"document_id"`
	ElementIndex int            `json:"element_index"`
	Kind         string         `json:"kind"`
	Text         string         `json:"text"`
	Summary      *string        `json:"summary"`
	Caption      *string        `json:"caption"`
	AssetPath    *string        `json:"asset_path"`
	PageNo       *int           `json:"page_no"`
	BBox         any            `json:"bbox"`
	Metadata     map[string]any `json:"metadata"`
}

func ElementRefs(elements []convert.Element, documentID string, start, end, index int) []ElementRef {
	var refs []ElementRef
	for _, element := range elements {
		if element.Kind == "text" || !overlaps(element, start, end, index) {
			continue
		}
		refs = append(refs, RefFor(element, documentID))
		if len(refs) >= MaxElementRefs {
			break
		}
	}
	return refs
}

func RefFor(element convert.Element, documentID string) ElementRef {
	ref := ElementRef{
		DocumentID:   documentID,
		ElementIndex: element.Index,
		Kind:         element.Kind,
		Text:         truncate(element.Text, ElementRefLimit),
		PageNo:       element.Page,
		BBox:         element.BBox,
		Metadata:     maps.Clone(element.Metadata),
	}
	if ref.Metadata == nil {
		ref.Metadata = map[string]any{}
	}
	if element.Caption != "" {
		caption := element.Caption
		ref.Caption = &caption
	}
	return ref
}

func PieceMetadata(pieces []Piece, firstIndex int, documentID string, elements []convert.Element) []map[string]any {
	metadata := make([]map[string]any, len(pieces))
	for offset, piece := range pieces {
		item := map[string]any{"char_start": piece.CharStart, "char_end": piece.CharEnd}
		if refs := ElementRefs(elements, documentID, piece.CharStart, piece.CharEnd, firstIndex+offset); len(refs) > 0 {
			kinds := map[string]bool{}
			for _, ref := range refs {
				kinds[ref.Kind] = true
			}
			item[elementRefsField] = refs
			item[contentKindField] = slices.Sorted(maps.Keys(kinds))
		}
		metadata[offset] = item
	}
	return metadata
}

func overlaps(element convert.Element, start, end, index int) bool {
	if !element.Located {
		return index == 0
	}
	return element.CharStart < end && element.CharEnd > start
}

func truncate(s string, limit int) string {
	count := 0
	for i := range s {
		if count == limit {
			return s[:i]
		}
		count++
	}
	return s
}
