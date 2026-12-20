package chat

import (
	"strings"
	"testing"

	"github.com/bigint/rag.computer/server/model"
)

func ptr[T any](v T) *T {
	return &v
}

func TestModelMessagesMatchPythonTemplate(t *testing.T) {
	sources := []model.ChatSource{
		{
			ID:               "c1",
			Text:             "Refunds take 5 days.",
			DocumentID:       ptr("doc-1"),
			DocumentFilename: ptr("policy.pdf"),
			ChunkIndex:       ptr(2),
			PageNo:           ptr(3),
			Metadata: map[string]any{
				"section":           "billing",
				"document_metadata": map[string]any{"team": "ops", "año": 2024.0, "ratio": 0.5},
			},
			MultimodalElements: []model.ChatElementRef{
				{Kind: "table", Text: "raw", Summary: ptr("Refund table")},
				{Kind: "image"},
			},
		},
		{ID: "c2", Text: "Second.", ChunkIndex: ptr(0), Metadata: map[string]any{}},
	}
	messages := modelMessages("Be brief.", "docs", sources, "How long?", 120000, true)
	if len(messages) != 2 || messages[0].Role != "system" || messages[1].Role != "user" || messages[1].Content != "How long?" {
		t.Fatalf("messages = %+v", messages)
	}
	want := "Be brief.\n\nRetrieved context from collection \"docs\":\n\n" +
		"[1] (document_id doc-1, filename policy.pdf, chunk 2, page 3) Refunds take 5 days." +
		"\nDocument metadata: {\"a\\u00f1o\": 2024, \"ratio\": 0.5, \"team\": \"ops\"}" +
		"\n\nRetrieved elements:\n- table: Refund table\n- image" +
		"\n\n---\n\n" +
		"[2] (chunk 0) Second."
	if messages[0].Content != want {
		t.Fatalf("system prompt =\n%q\nwant\n%q", messages[0].Content, want)
	}
}

func TestContextBlockWithoutSourcesOrElements(t *testing.T) {
	if got := contextBlock(nil, 1000, false); got != noChunksText {
		t.Fatalf("got %q", got)
	}
	source := model.ChatSource{Text: "x", ChunkIndex: ptr(0),
		MultimodalElements: []model.ChatElementRef{{Kind: "table", Text: "t"}}}
	if got := contextBlock([]model.ChatSource{source}, 1000, false); got != "[1] (chunk 0) x" {
		t.Fatalf("got %q", got)
	}
}

func TestContextBlockBudget(t *testing.T) {
	long := strings.Repeat("é", 500)
	sources := []model.ChatSource{{Text: long}, {Text: long}}
	got := contextBlock(sources, 100, false)
	if runeCount(got) != len("[1] ")+100-4-16 {
		t.Fatalf("got %d runes", runeCount(got))
	}
	if strings.Contains(got, "[2]") {
		t.Fatalf("second source should not fit: %q", got)
	}
}

func TestDocumentMetadataWithoutChunkIndexUsesWholeMetadata(t *testing.T) {
	source := model.ChatSource{Metadata: map[string]any{"k": "v"}}
	if got := metadataContext(source); got != "\nDocument metadata: {\"k\": \"v\"}" {
		t.Fatalf("got %q", got)
	}
	source.ChunkIndex = ptr(1)
	if got := metadataContext(source); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestPythonJSON(t *testing.T) {
	got := pythonJSON(map[string]any{
		"b": []any{true, nil, 1.5, 3.0, "q\"\n"},
		"a": map[string]any{"z": 1e-5, "y": 1e20},
		"e": "😀",
	})
	want := `{"a": {"y": 1e+20, "z": 1e-05}, "b": [true, null, 1.5, 3, "q\"\n"], "e": "\ud83d\ude00"}`
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestEffectiveSearchMode(t *testing.T) {
	cases := []struct {
		mode    model.SearchMode
		message string
		want    model.SearchMode
	}{
		{model.SearchSemantic, "what is the refund policy", model.SearchSemantic},
		{model.SearchSemantic, "status of order ORD-2024-000123", model.SearchHybrid},
		{model.SearchSemantic, "abcdefghijklmnop without digits", model.SearchSemantic},
		{model.SearchSemantic, "short a1", model.SearchSemantic},
		{model.SearchKeyword, "ORD-2024-000123", model.SearchKeyword},
	}
	for _, c := range cases {
		if got := effectiveSearchMode(c.mode, c.message); got != c.want {
			t.Errorf("effectiveSearchMode(%q, %q) = %q, want %q", c.mode, c.message, got, c.want)
		}
	}
}

func TestDocumentIDsIn(t *testing.T) {
	message := "see 0190a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b and 0190A1B2C3D47E5F8A9B0C1D2E3F4A5B, " +
		"not a0190a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b nor 0190a1b2c3d47e5f8a9b0c1d2e3f4a5bff, " +
		"again 0190a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b and ffffffff-0000-4000-8000-000000000001."
	ids := documentIDsIn(message)
	if len(ids) != 2 {
		t.Fatalf("ids = %v", ids)
	}
	if ids[0].String() != "0190a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b" || ids[1].String() != "ffffffff-0000-4000-8000-000000000001" {
		t.Fatalf("ids = %v", ids)
	}
}

func TestMetadataMatches(t *testing.T) {
	metadata := map[string]any{"team": "ops", "year": 2024.0, "public": true}
	cases := []struct {
		filters map[string]any
		want    bool
	}{
		{nil, true},
		{map[string]any{"team": "ops"}, true},
		{map[string]any{"team": "eng"}, false},
		{map[string]any{"year": map[string]any{"$gte": 2024.0, "$lt": 2025.0}}, true},
		{map[string]any{"year": map[string]any{"$gt": 2024.0}}, false},
		{map[string]any{"team": map[string]any{"$in": []any{"eng", "ops"}}}, true},
		{map[string]any{"missing": map[string]any{"$ne": "x"}}, true},
		{map[string]any{"public": 1.0}, true},
		{map[string]any{"team": map[string]any{}}, false},
	}
	for _, c := range cases {
		if got := metadataMatches(metadata, c.filters); got != c.want {
			t.Errorf("metadataMatches(%v) = %v, want %v", c.filters, got, c.want)
		}
	}
}
