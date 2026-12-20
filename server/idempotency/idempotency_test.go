package idempotency

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bigint/rag.computer/server/auth"
)

func TestKeyHashSeparatesMethodAndPath(t *testing.T) {
	base := keyHash("abc", http.MethodPost, "/v1/collections")
	if base != keyHash("abc", http.MethodPost, "/v1/collections") {
		t.Fatal("the same key, method and path must hash the same")
	}
	others := []string{
		keyHash("abd", http.MethodPost, "/v1/collections"),
		keyHash("abc", http.MethodPut, "/v1/collections"),
		keyHash("abc", http.MethodPost, "/v1/collections/docs"),
	}
	for _, other := range others {
		if other == base {
			t.Fatalf("hash collision: %s", other)
		}
	}
	if len(base) != 64 {
		t.Fatalf("want a hex sha256, got %q", base)
	}
}

func TestPrincipalKeyHashesTheCredential(t *testing.T) {
	keyed := httptest.NewRequest(http.MethodPost, "/v1/collections", nil)
	keyed.Header.Set("Authorization", "Bearer "+auth.APIKeyPrefix+"secret")
	got := principalKey(keyed, nil)
	if !strings.HasPrefix(got, "key:") || strings.Contains(got, "secret") {
		t.Fatalf("api key principal = %q", got)
	}
	if got != principalKey(keyed, nil) {
		t.Fatal("api key principal must be stable")
	}

	other := httptest.NewRequest(http.MethodPost, "/v1/collections", nil)
	other.Header.Set("Authorization", "Bearer "+auth.APIKeyPrefix+"other")
	if principalKey(other, nil) == got {
		t.Fatal("different keys must give different principals")
	}

	session := httptest.NewRequest(http.MethodPost, "/v1/collections", nil)
	session.AddCookie(&http.Cookie{Name: auth.CookieName, Value: "token"})
	if got := principalKey(session, nil); !strings.HasPrefix(got, "sess:") || strings.Contains(got, "token") {
		t.Fatalf("session principal = %q", got)
	}

	anonymous := httptest.NewRequest(http.MethodPost, "/v1/collections", nil)
	anonymous.RemoteAddr = "192.0.2.7:4000"
	if got := principalKey(anonymous, nil); got != "ip:192.0.2.7" {
		t.Fatalf("ip principal = %q", got)
	}

	nowhere := httptest.NewRequest(http.MethodPost, "/v1/collections", nil)
	nowhere.RemoteAddr = ""
	first, second := principalKey(nowhere, nil), principalKey(nowhere, nil)
	if !strings.HasPrefix(first, "anon:") || first == second {
		t.Fatalf("anonymous principals must be unique: %q %q", first, second)
	}
}

func TestBodyDigest(t *testing.T) {
	if bytes.Equal(bodyDigest([]byte(`{"a":1}`)), bodyDigest([]byte(`{"a":2}`))) {
		t.Fatal("different bodies must digest differently")
	}
	if !bytes.Equal(bodyDigest(nil), bodyDigest([]byte{})) {
		t.Fatal("an empty body digests like a missing one")
	}
}

func TestApplies(t *testing.T) {
	cases := []struct {
		method, path, contentType string
		length                    int64
		want                      bool
	}{
		{http.MethodPost, "/v1/collections", "application/json", 10, true},
		{http.MethodDelete, "/v1/collections/x", "", 0, true},
		{http.MethodGet, "/v1/collections", "", 0, false},
		{http.MethodPost, "/v1/auth/login", "application/json", 10, false},
		{http.MethodPost, "/v1/collections/x/documents", "multipart/form-data; boundary=x", 10, false},
		{http.MethodPost, "/v1/collections", "application/json", maxBody + 1, false},
		{http.MethodPost, "/mcp", "application/json", 10, false},
	}
	for _, c := range cases {
		r := httptest.NewRequest(c.method, c.path, nil)
		r.Header.Set("Content-Type", c.contentType)
		r.ContentLength = c.length
		if got := applies(r); got != c.want {
			t.Errorf("%s %s %q: applies = %v, want %v", c.method, c.path, c.contentType, got, c.want)
		}
	}
}

func TestOneTimeRoutes(t *testing.T) {
	cases := map[string]bool{
		"/v1/admin/api-keys":          true,
		"/v1/admin/api-keys/x/rotate": true,
		"/v1/admin/mcp-servers":       true,
		"/v1/admin/webhooks":          true,
		"/v1/admin/api-keysx":         false,
		"/v1/collections":             false,
	}
	for path, want := range cases {
		if got := isOneTime(httptest.NewRequest(http.MethodPost, path, nil)); got != want {
			t.Errorf("%s: one-time = %v, want %v", path, got, want)
		}
	}
	if isOneTime(httptest.NewRequest(http.MethodPatch, "/v1/admin/api-keys/x", nil)) {
		t.Error("only POST is one-time")
	}
}

func TestReadSmallBodyKeepsLargeBodiesIntact(t *testing.T) {
	large := strings.Repeat("x", maxBody+10)
	r := httptest.NewRequest(http.MethodPost, "/v1/collections", strings.NewReader(large))
	r.ContentLength = -1
	_, fits, err := readSmallBody(r)
	if err != nil || fits {
		t.Fatalf("fits = %v, err = %v", fits, err)
	}
	rest, _ := io.ReadAll(r.Body)
	if string(rest) != large {
		t.Fatal("the body must be readable in full after peeking")
	}
}

func TestRecordJudge(t *testing.T) {
	body := bodyDigest([]byte("a"))
	now := time.Now()
	cases := []struct {
		name string
		r    record
		want state
	}{
		{"running", record{createdAt: now}, stateInFlight},
		{"one time", record{completed: true, status: 201, bodyDigest: body}, stateOneTime},
		{"other body", record{completed: true, status: 200, response: []byte{}, bodyDigest: bodyDigest([]byte("b"))}, stateMismatch},
		{"replay", record{completed: true, status: 200, response: []byte("{}"), bodyDigest: body}, stateReplay},
	}
	for _, c := range cases {
		if got := c.r.judge(entry{body: body}); got != c.want {
			t.Errorf("%s: judge = %v, want %v", c.name, got, c.want)
		}
	}
	if !(record{createdAt: now.Add(-2 * inFlightFor)}).expired(now) {
		t.Error("a stale in-flight claim expires")
	}
	if (record{completed: true, completedAt: now.Add(-time.Hour)}).expired(now) {
		t.Error("a fresh outcome doesn't expire")
	}
	if !(record{completed: true, completedAt: now.Add(-keepFor)}).expired(now) {
		t.Error("an outcome older than a day expires")
	}
}

func TestCaptureStopsBufferingLargeResponses(t *testing.T) {
	recorder := httptest.NewRecorder()
	c := &capture{ResponseWriter: recorder}
	c.Header().Set("Content-Type", "application/json")
	c.WriteHeader(http.StatusCreated)
	_, _ = c.Write([]byte(strings.Repeat("y", maxBody)))
	if got := c.result(true); !got.replayable || got.status != http.StatusCreated || got.contentType != "application/json" {
		t.Fatalf("result = %+v", got)
	}
	_, _ = c.Write([]byte("z"))
	if c.result(true).replayable {
		t.Fatal("responses over the limit aren't replayable")
	}
	if recorder.Body.Len() != maxBody+1 {
		t.Fatal("the client must still get the whole body")
	}
}
