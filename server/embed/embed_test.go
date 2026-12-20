package embed

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/urlsafe"
)

func TestRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		header http.Header
		body   string
		want   time.Duration
		ok     bool
	}{
		{http.Header{"Retry-After-Ms": {"1500"}}, "", 1500 * time.Millisecond, true},
		{http.Header{"Retry-After": {"3"}}, "", 3 * time.Second, true},
		{http.Header{"Retry-After": {now.Add(7 * time.Second).Format(http.TimeFormat)}}, "", 7 * time.Second, true},
		{nil, `{"error":{"message":"Rate limit reached. Please try again in 2.5s."}}`, 2500 * time.Millisecond, true},
		{nil, "try again in 120ms", 120 * time.Millisecond, true},
		{nil, "Try Again In 4 seconds", 4 * time.Second, true},
		{nil, "slow down", 0, false},
	}
	for _, c := range cases {
		got, ok := retryAfter(c.header, c.body, now)
		if got != c.want || ok != c.ok {
			t.Errorf("retryAfter(%v, %q) = %v, %v; want %v, %v", c.header, c.body, got, ok, c.want, c.ok)
		}
	}
}

func TestRateLimitDelayIsCapped(t *testing.T) {
	err := &ProviderError{Status: 429, Header: http.Header{"Retry-After": {"600"}}}
	if got := rateLimitDelay(err, time.Second); got != maxRateLimitDelay {
		t.Errorf("rateLimitDelay = %v, want %v", got, maxRateLimitDelay)
	}
	if got := rateLimitDelay(&ProviderError{Status: 429}, 2*time.Second); got != 2*time.Second {
		t.Errorf("rateLimitDelay fallback = %v, want 2s", got)
	}
}

func TestLimiterAIMD(t *testing.T) {
	l := newLimiter(8)
	ctx := context.Background()
	ceiling := func() int { return 8 }
	if err := l.acquire(ctx, ceiling); err != nil {
		t.Fatal(err)
	}
	limit, changed := l.rateLimited(0)
	if !changed || limit != 4 {
		t.Fatalf("after a 429 limit = %v changed = %v, want 4 true", limit, changed)
	}
	if err := l.acquire(ctx, ceiling); err != nil {
		t.Fatal(err)
	}
	if limit, changed := l.rateLimited(0); changed || limit != 4 {
		t.Fatalf("a second 429 within the guard changed the limit to %v", limit)
	}
	l.lastDecrease = time.Time{}
	l.cooldownUntil = time.Time{}
	for range 10 {
		_ = l.acquire(ctx, ceiling)
		l.rateLimited(0)
		l.lastDecrease = time.Time{}
		l.cooldownUntil = time.Time{}
	}
	if l.limit != minLimit {
		t.Fatalf("limit fell to %v, want the floor %v", l.limit, minLimit)
	}
	_ = l.acquire(ctx, ceiling)
	l.succeeded(8)
	if l.limit != 2 {
		t.Fatalf("after a success from 1 the limit is %v, want 2", l.limit)
	}
	for range 100 {
		_ = l.acquire(ctx, ceiling)
		l.succeeded(3)
	}
	if l.limit != 3 {
		t.Fatalf("limit grew to %v past the ceiling 3", l.limit)
	}
	if l.inflight != 0 {
		t.Fatalf("inflight = %d, want 0", l.inflight)
	}
}

func TestLimiterBlocksAtLimit(t *testing.T) {
	l := newLimiter(1)
	ceiling := func() int { return 1 }
	if err := l.acquire(context.Background(), ceiling); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := l.acquire(ctx, ceiling); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("second acquire = %v, want a deadline error", err)
	}
	done := make(chan error, 1)
	go func() { done <- l.acquire(context.Background(), ceiling) }()
	l.succeeded(1)
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("release didn't wake the waiter")
	}
}

func TestTruncate(t *testing.T) {
	long := strings.Repeat("é", 2100)
	out, cut := Truncate([]string{"short", long}, "embed-english-v3.0")
	if cut != 1 || out[0] != "short" {
		t.Fatalf("Truncate cut %d texts, first = %q", cut, out[0])
	}
	if got := len([]rune(out[1])); got != 2000 {
		t.Fatalf("truncated text has %d characters, want 2000", got)
	}
	if _, cut := Truncate([]string{strings.Repeat("a", 32000)}, "unknown-model"); cut != 0 {
		t.Fatalf("32000 characters were cut for the default limit")
	}
	if out, _ := Truncate([]string{"a\xffb"}, "x"); out[0] != "a\uFFFDb" {
		t.Fatalf("invalid UTF-8 wasn't repaired: %q", out[0])
	}
}

func TestBatches(t *testing.T) {
	s := &spec{maxInputs: 3, maxChars: 10}
	got := s.batches([]string{"aaaa", "bbbb", "cccc", "d", "e", "f", "g"})
	want := [][]string{{"aaaa", "bbbb"}, {"cccc", "d", "e"}, {"f", "g"}}
	if len(got) != len(want) {
		t.Fatalf("batches = %v, want %v", got, want)
	}
	for i := range want {
		if strings.Join(got[i], ",") != strings.Join(want[i], ",") {
			t.Fatalf("batches = %v, want %v", got, want)
		}
	}
	if got := s.batches([]string{strings.Repeat("x", 50)}); len(got) != 1 {
		t.Fatalf("an oversized single text made %d batches", len(got))
	}
}

func TestQueryCache(t *testing.T) {
	c := newQueryCache(2)
	now := time.Now()
	c.put("a", []float32{1}, now.Add(time.Minute))
	c.put("b", []float32{2}, now.Add(time.Minute))
	c.get("a", now)
	c.put("c", []float32{3}, now.Add(time.Minute))
	if _, ok := c.get("b", now); ok {
		t.Fatal("least recently used entry survived")
	}
	if _, ok := c.get("a", now); !ok {
		t.Fatal("recently used entry was evicted")
	}
	if _, ok := c.get("c", now.Add(2*time.Minute)); ok {
		t.Fatal("expired entry was returned")
	}
}

func TestPackVector(t *testing.T) {
	vector := []float32{0.5, -1.25, 3e-7}
	got, err := unpackVector(packVector(vector), 3)
	if err != nil || got[0] != vector[0] || got[1] != vector[1] || got[2] != vector[2] {
		t.Fatalf("round trip = %v, %v", got, err)
	}
	if _, err := unpackVector(packVector(vector), 4); err == nil {
		t.Fatal("a short blob unpacked")
	}
}

func TestOpenAICall(t *testing.T) {
	var seen map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &seen)
		if r.URL.Path != "/v1/embeddings" || r.Header.Get("Authorization") != "Bearer k" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"data":[{"index":1,"embedding":[3,4]},{"index":0,"embedding":[1,2]}]}`))
	}))
	defer server.Close()
	client, root, err := urlsafe.Policy{AllowPrivate: true}.Lazy(server.URL+"/v1", 0)
	if err != nil {
		t.Fatal(err)
	}
	id := catalog.Embedding{Provider: "openai", Model: "text-embedding-3-small", APIKey: "k", Dimension: 2}
	vectors, err := specs["openai"].call(context.Background(), client, root, id, []string{"a", "b"}, inputDocument)
	if err != nil {
		t.Fatal(err)
	}
	if vectors[0][0] != 1 || vectors[1][0] != 3 {
		t.Fatalf("vectors weren't ordered by index: %v", vectors)
	}
	if seen["dimensions"] != float64(2) {
		t.Fatalf("dimensions weren't sent for text-embedding-3: %v", seen)
	}
	id.Dimension = 3
	_, err = specs["openai"].call(context.Background(), client, root, id, []string{"a", "b"}, inputDocument)
	var dimension *DimensionError
	if !errors.As(err, &dimension) {
		t.Fatalf("a dimension mismatch returned %v", err)
	}
}

func TestCohereCallAndRateLimit(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.Header().Set("Retry-After", "2")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		var body cohereBody
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		if body.InputType != "search_query" || r.URL.Path != "/v2/embed" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"embeddings":{"float":[[0.1,0.2]]}}`))
	}))
	defer server.Close()
	client, root, _ := urlsafe.Policy{AllowPrivate: true}.Lazy(server.URL, 0)
	id := catalog.Embedding{Provider: "cohere", Model: "embed-english-v3.0", Dimension: 2}
	_, err := specs["cohere"].call(context.Background(), client, root, id, []string{"q"}, inputQuery)
	if !isRateLimited(err) || rateLimitDelay(err, time.Second) != 2*time.Second {
		t.Fatalf("first call = %v, want a 429 with a 2s delay", err)
	}
	vectors, err := specs["cohere"].call(context.Background(), client, root, id, []string{"q"}, inputQuery)
	if err != nil || len(vectors) != 1 {
		t.Fatalf("second call = %v, %v", vectors, err)
	}
}

func TestTransient(t *testing.T) {
	if !transient(&ProviderError{Status: 503}) || transient(&ProviderError{Status: 400}) {
		t.Fatal("status classification is wrong")
	}
	if transient(&DimensionError{}) || transient(ErrCountMismatch) {
		t.Fatal("permanent errors were marked transient")
	}
	if !transient(context.DeadlineExceeded) {
		t.Fatal("a timeout wasn't transient")
	}
}

func TestCategory(t *testing.T) {
	cases := map[string]error{
		CategoryAuthFailed:    &ProviderError{Status: 401},
		CategoryRateLimited:   &ProviderError{Status: 429},
		CategoryTimeout:       context.DeadlineExceeded,
		CategoryMisconfigured: ErrMissingBaseURL,
		CategoryNotConfigured: ErrNoProbeTarget,
		CategoryUnknown:       errors.New("boom"),
	}
	for want, err := range cases {
		if got := Category(err); got != want {
			t.Errorf("Category(%v) = %q, want %q", err, got, want)
		}
	}
}
