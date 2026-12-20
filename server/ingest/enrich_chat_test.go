package ingest

import (
	"context"
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSummarizeSendsOneUserMessageAndReadsTheFirstChoice(t *testing.T) {
	var got chatRequest
	var auth, path string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth, path = r.Header.Get("Authorization"), r.URL.Path
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &got); err != nil {
			t.Errorf("decode request: %v", err)
		}
		_, _ = io.WriteString(w, `{"id":"x","choices":[{"message":{"role":"assistant","content":"A table of totals."}}]}`)
	}))
	defer server.Close()

	summary, err := summarize(context.Background(), server.Client(), server.URL+"/v1/", "key-1", "gpt-4o-mini", 0.2,
		"Summarize this.")
	if err != nil {
		t.Fatal(err)
	}
	if summary != "A table of totals." {
		t.Errorf("summary = %q", summary)
	}
	if auth != "Bearer key-1" || path != "/v1/chat/completions" {
		t.Errorf("auth %q path %q", auth, path)
	}
	if got.Model != "gpt-4o-mini" || got.Temperature != 0.2 || len(got.Messages) != 1 ||
		got.Messages[0].Role != "user" || got.Messages[0].Content[0].Type != "text" ||
		got.Messages[0].Content[0].Text != "Summarize this." {
		t.Errorf("request = %+v", got)
	}
}

func TestSummarizeReportsProviderStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":{"message":"bad key sk-secretsecretsecret"}}`, http.StatusUnauthorized)
	}))
	defer server.Close()
	_, err := summarize(context.Background(), server.Client(), server.URL, "k", "m", 0, "p")
	if err == nil || publicEnrichmentError(err) != "The chat provider answered with status 401." {
		t.Fatalf("err = %v", err)
	}
}

func TestEnrichmentPromptMatchesPython(t *testing.T) {
	caption, context := "Totals", strings.Repeat("c", 2500)
	prompt := enrichmentPrompt(element{kind: "table", text: "| a | b |", caption: &caption, context: &context})
	want := "Summarize this retrieved document element for grounded retrieval.\n\nElement kind: table\n\n" +
		"Caption: Totals\n\nExtracted text:\n| a | b |\n\nNearby context:\n" + strings.Repeat("c", 2000)
	if prompt != want {
		t.Errorf("prompt = %q", prompt)
	}
}
