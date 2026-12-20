package urlsafe

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestBlocked(t *testing.T) {
	cases := []struct {
		addr        string
		blocked     bool
		allowedPriv bool
	}{
		{"8.8.8.8", false, false},
		{"2606:4700:4700::1111", false, false},
		{"127.0.0.1", true, false},
		{"::1", true, false},
		{"10.1.2.3", true, false},
		{"172.16.0.1", true, false},
		{"192.168.1.1", true, false},
		{"100.64.0.1", true, false},
		{"fd00::1", true, false},
		{"::ffff:10.0.0.1", true, false},
		{"169.254.169.254", true, true},
		{"fe80::1", true, true},
		{"0.0.0.0", true, true},
		{"::", true, true},
		{"224.0.0.1", true, true},
		{"ff02::1", true, true},
		{"192.0.2.10", true, true},
		{"240.0.0.1", true, true},
		{"2001:db8::1", true, true},
	}
	for _, c := range cases {
		addr := netip.MustParseAddr(c.addr)
		if got := Blocked(addr, false); got != c.blocked {
			t.Errorf("Blocked(%s, false) = %v, want %v", c.addr, got, c.blocked)
		}
		if got := Blocked(addr, true); got != c.allowedPriv {
			t.Errorf("Blocked(%s, true) = %v, want %v", c.addr, got, c.allowedPriv)
		}
	}
}

func TestNormalizeRoot(t *testing.T) {
	good := map[string]string{
		"https://API.OpenAI.com/v1/":    "https://api.openai.com/v1",
		"https://api.openai.com:443/v1": "https://api.openai.com/v1",
		"http://tei:80/v1":              "http://tei/v1",
		"http://127.0.0.1:8080/v1?x=1":  "http://127.0.0.1:8080/v1",
		"http://[::1]:8080":             "http://[::1]:8080",
	}
	for raw, want := range good {
		got, err := NormalizeRoot(raw)
		if err != nil || got != want {
			t.Errorf("NormalizeRoot(%q) = %q, %v; want %q", raw, got, err, want)
		}
	}
	for _, raw := range []string{"ftp://example.com", "https://user:pw@example.com", "https:///path", "example.com"} {
		if _, err := NormalizeRoot(raw); err == nil {
			t.Errorf("NormalizeRoot(%q) succeeded, want an error", raw)
		}
	}
}

func TestCheckBaseURL(t *testing.T) {
	cases := []struct {
		raw          string
		allowlist    []string
		allowPrivate bool
		ok           bool
	}{
		{"https://8.8.8.8/v1", nil, false, true},
		{"http://8.8.8.8/v1", nil, false, false},
		{"http://8.8.8.8/v1", nil, true, false},
		{"http://127.0.0.1:8080/v1", nil, false, false},
		{"http://127.0.0.1:8080/v1", nil, true, true},
		{"http://127.0.0.1:8080/v1", []string{"http://127.0.0.1:8080/v1/"}, false, true},
		{"https://169.254.169.254", nil, true, false},
		{"https://10.0.0.1", nil, false, false},
	}
	for _, c := range cases {
		err := CheckBaseURL(c.raw, c.allowlist, c.allowPrivate)
		if (err == nil) != c.ok {
			t.Errorf("CheckBaseURL(%q, %v, %v) = %v, want ok=%v", c.raw, c.allowlist, c.allowPrivate, err, c.ok)
		}
		if err != nil && !IsUnsafe(err) {
			t.Errorf("CheckBaseURL(%q) error %v isn't an unsafe error", c.raw, err)
		}
	}
}

func TestClientRefusesLoopbackAtDial(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer server.Close()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL, nil)
	if _, err := NewClient(Options{}).Do(req); err == nil || !IsUnsafe(err) {
		t.Fatalf("public client reached a loopback server: %v", err)
	}
	req, _ = http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL, nil)
	resp, err := NewClient(Options{AllowPrivate: true}).Do(req)
	if err != nil {
		t.Fatalf("private client couldn't reach a loopback server: %v", err)
	}
	resp.Body.Close()
}

func TestClientRefusesCrossHostRedirect(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer other.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusFound)
	}))
	defer server.Close()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL, nil)
	if _, err := NewClient(Options{AllowPrivate: true}).Do(req); err == nil || !IsUnsafe(err) {
		t.Fatalf("client followed a cross-host redirect: %v", err)
	}
}
