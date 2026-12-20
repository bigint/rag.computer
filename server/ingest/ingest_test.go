package ingest

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/bigint/rag.computer/server/chunk"
	"github.com/bigint/rag.computer/server/convert"
	"github.com/bigint/rag.computer/server/embed"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/storage"
)

func TestSanitizeRedactsSecretsAndCapsTheLength(t *testing.T) {
	cases := map[string]string{
		"key sk-abcdefghijklmnop failed":            "key [REDACTED] failed",
		"anthropic sk-ant-abcdefghij leaked":        "anthropic [REDACTED] leaked",
		"google AIzaSyA1234567890abcdefghijk here":  "google [REDACTED] here",
		"Authorization: " + strings.Repeat("a", 40): "Authorization: [REDACTED]",
		"api_key=" + strings.Repeat("b", 39):        "api_key=" + strings.Repeat("b", 39),
		"plain words stay":                          "plain words stay",
	}
	for input, want := range cases {
		if got := sanitize(input); got != want {
			t.Errorf("sanitize(%q) = %q, want %q", input, got, want)
		}
	}
	long := strings.Repeat("é", messageLimit+20)
	if got := []rune(sanitize(long)); len(got) != messageLimit {
		t.Errorf("sanitize kept %d runes, want %d", len(got), messageLimit)
	}
}

func TestRetryDelayDoublesUpToThirtySecondsPlusBoundedJitter(t *testing.T) {
	cases := []struct {
		attempt int
		jitter  float64
		want    time.Duration
	}{
		{1, 0, 2 * time.Second},
		{2, 0, 4 * time.Second},
		{2, 1, 8 * time.Second},
		{5, 0, 30 * time.Second},
		{5, 1, 40 * time.Second},
		{9, 0.5, 35 * time.Second},
	}
	for _, c := range cases {
		if got := retryDelay(c.attempt, c.jitter); got != c.want {
			t.Errorf("retryDelay(%d, %v) = %v, want %v", c.attempt, c.jitter, got, c.want)
		}
	}
}

func TestOnlyValidationAndDecodeErrorsArePermanent(t *testing.T) {
	permanentErrors := []error{
		permanent("Document produced no chunks.", nil),
		&convert.PermanentError{Message: "Unsupported file type '.exe'."},
		&embed.DimensionError{Provider: "openai", Model: "m", Got: 3, Want: 4},
		fmt.Errorf("embed: %w", embed.ErrNonFinite),
		embed.ErrUnknownProvider,
		httpapi.ErrMessage(409, "That vector has 3 dimensions; this collection expects 4."),
		storage.ErrNotFound,
	}
	for _, err := range permanentErrors {
		if !isPermanent(err) {
			t.Errorf("%v should be permanent", err)
		}
	}
	retryable := []error{
		&convert.TransientError{Message: "Docling isn't reachable."},
		&embed.ProviderError{Provider: "openai", Status: 500},
		errors.New("insert vectors: connection reset"),
	}
	for _, err := range retryable {
		if isPermanent(err) {
			t.Errorf("%v should be retryable", err)
		}
	}
}

func TestPublicMessagesNeverLeakInternalErrors(t *testing.T) {
	cases := map[error]string{
		&convert.TransientError{Message: "Docling isn't reachable.", Err: errors.New("dial tcp 10.0.0.5:5001")}: "Docling isn't reachable.",
		fmt.Errorf("insert vectors: %w", errors.New(`ERROR: relation "chunks_x" does not exist`)):               internalFailure,
		permanent("Document produced no chunks.", nil):                                                          "Document produced no chunks.",
		fmt.Errorf("wrap: %w", embed.ErrCountMismatch):                                                          embed.ErrCountMismatch.Error(),
		&embed.ProviderError{Provider: "openai", Status: 401}:                                                   "The openai embedding request failed with status 401.",
	}
	for err, want := range cases {
		if got := publicMessage(err); got != want {
			t.Errorf("publicMessage(%v) = %q, want %q", err, got, want)
		}
	}
}

func TestSpansCoverEveryPieceInOrder(t *testing.T) {
	got := spans(7, 3)
	want := []span{{1, 0, 3}, {2, 3, 6}, {3, 6, 7}}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("spans(7, 3) = %v, want %v", got, want)
	}
	if got := spans(2, 0); len(got) != 2 {
		t.Fatalf("a zero batch size should fall back to one per batch, got %v", got)
	}
}

func TestChunkMetadataAddsPagesAndDocumentMetadata(t *testing.T) {
	page2 := 2
	pieces := []chunk.Piece{{Text: "first", CharStart: 0, CharEnd: 10}, {Text: "second", CharStart: 10, CharEnd: 20}}
	elements := []convert.Element{
		{Index: 0, Kind: "text", Text: "first", Located: true, CharStart: 0, CharEnd: 5},
		{Index: 1, Kind: "table", Text: "| a |", Page: &page2, Located: true, CharStart: 12, CharEnd: 18},
	}
	documentMetadata := map[string]any{"tenant": "acme", "char_start": 99, "page_no": 7}
	got := chunkMetadata(pieces, 0, "doc", elements, documentMetadata)
	if got[0]["tenant"] != "acme" || got[1]["tenant"] != "acme" {
		t.Errorf("document metadata wasn't copied: %v", got)
	}
	if got[0]["char_start"] != 0 || got[1]["char_start"] != 10 {
		t.Errorf("chunk offsets must win over document metadata: %v", got)
	}
	if _, ok := got[0]["page_no"]; ok {
		t.Errorf("a chunk with no paged element shouldn't get a page: %v", got[0])
	}
	if got[1]["page_no"] != 2 {
		t.Errorf("page_no = %v, want 2", got[1]["page_no"])
	}
	if kinds, _ := got[1]["content_kinds"].([]string); len(kinds) != 1 || kinds[0] != "table" {
		t.Errorf("content_kinds = %v, want [table]", got[1]["content_kinds"])
	}
	if _, ok := got[0]["multimodal_elements"]; ok {
		t.Errorf("text elements aren't referenced: %v", got[0])
	}
}

func TestChunkMetadataWithoutElementsHasOnlyOffsets(t *testing.T) {
	got := chunkMetadata([]chunk.Piece{{Text: "x", CharStart: 3, CharEnd: 4}}, 5, "doc", nil, nil)
	if len(got) != 1 || len(got[0]) != 2 || got[0]["char_start"] != 3 || got[0]["char_end"] != 4 {
		t.Fatalf("got %v", got)
	}
}

func TestGroupDigitsMatchesPythonThousandsSeparators(t *testing.T) {
	cases := map[int]string{0: "0", 999: "999", 1000: "1,000", 1234567: "1,234,567", -4321: "-4,321"}
	for n, want := range cases {
		if got := groupDigits(n); got != want {
			t.Errorf("groupDigits(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestEnrichmentStatusOnlyQueuesEnrichableKinds(t *testing.T) {
	if enrichmentStatus("table", true) != "pending" || enrichmentStatus("image", true) != "pending" {
		t.Error("tables and images should be queued for enrichment")
	}
	if enrichmentStatus("text", true) != "not_requested" || enrichmentStatus("table", false) != "not_requested" {
		t.Error("text, or a collection without enrichment, shouldn't be queued")
	}
}

func TestBellWakesEveryWaiter(t *testing.T) {
	b := newBell()
	first, second := b.wait(), b.wait()
	b.ring()
	for _, ch := range []<-chan struct{}{first, second} {
		select {
		case <-ch:
		case <-time.After(time.Second):
			t.Fatal("a waiter wasn't woken")
		}
	}
	select {
	case <-b.wait():
		t.Fatal("a new wait shouldn't see an old ring")
	default:
	}
}
