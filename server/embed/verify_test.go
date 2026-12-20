package embed

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bigint/rag.computer/server/urlsafe"
)

func TestVerifyWith(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Header.Get("Authorization") {
		case "Bearer good":
			w.WriteHeader(http.StatusOK)
		case "Bearer gone":
			w.WriteHeader(http.StatusNotFound)
		case "Bearer broken":
			w.WriteHeader(http.StatusBadGateway)
		default:
			w.WriteHeader(http.StatusUnauthorized)
		}
	}))
	defer server.Close()
	private := urlsafe.Policy{AllowPrivate: true}
	cases := []struct {
		policy urlsafe.Policy
		key    string
		base   string
		want   string
	}{
		{private, "good", server.URL, ""},
		{private, "bad", server.URL, CodeInvalidKey},
		{private, "gone", server.URL, CodeNotFound},
		{private, "broken", server.URL, CodeProviderError},
		{private, "good", "", CodeMissingBaseURL},
		{urlsafe.Policy{}, "good", server.URL, CodeUnsafeBaseURL},
		{urlsafe.Policy{Allowlist: []string{server.URL + "/"}}, "good", server.URL, ""},
	}
	for _, c := range cases {
		got := CheckResult(VerifyWith(context.Background(), c.policy, "openai_compatible", "m", c.key, c.base))
		if got.Code != c.want || got.OK != (c.want == "") {
			t.Errorf("verify key=%s base=%q = %+v, want code %q", c.key, c.base, got, c.want)
		}
		if !got.OK && got.Message == "" {
			t.Errorf("verify key=%s gave no message", c.key)
		}
	}
}
