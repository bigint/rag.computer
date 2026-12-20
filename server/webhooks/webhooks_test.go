package webhooks

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestSignMatchesThePythonScheme(t *testing.T) {
	got := Sign("whsec_test", "1700000000", []byte(`{"event":"webhook.test"}`))
	want := "sha256=1d83e338c8b0156315e4b02e94f96d83e4260098aa05dead2a856d36245f342f"
	if got != want {
		t.Fatalf("Sign = %q, want %q", got, want)
	}
}

func TestSignedHeadersCarryTheTimestampTheyWereSignedWith(t *testing.T) {
	header := http.Header{}
	payload := []byte(`{"a":1}`)
	at := time.Unix(1700000123, 0)
	signedHeaders(header, payload, "whsec_x", "collection.created", "d-1", at)
	if header.Get("X-BigRAG-Timestamp") != "1700000123" {
		t.Fatalf("timestamp header = %q", header.Get("X-BigRAG-Timestamp"))
	}
	if header.Get("X-BigRAG-Signature") != Sign("whsec_x", "1700000123", payload) {
		t.Fatal("signature header doesn't match the payload and timestamp")
	}
	if header.Get("X-BigRAG-Event") != "collection.created" || header.Get("X-BigRAG-Delivery") != "d-1" {
		t.Fatal("event or delivery header is wrong")
	}
	if header.Get("User-Agent") != "bigrag-webhooks/1.0" || header.Get("Content-Type") != "application/json" {
		t.Fatal("user agent or content type is wrong")
	}
}

func TestNewSecretLooksLikePythonsTokenURLSafe(t *testing.T) {
	secret := NewSecret()
	if !strings.HasPrefix(secret, "whsec_") || len(secret) != len("whsec_")+43 {
		t.Fatalf("secret %q has the wrong shape", secret)
	}
	if strings.ContainsAny(secret, "+/=") {
		t.Fatalf("secret %q isn't URL safe", secret)
	}
}

func TestRetriesFollowTheDelaysWithAQuarterJitter(t *testing.T) {
	rules := schedule{delays: []int{10, 30, 90}}
	cases := []struct {
		attempt int
		unit    float64
		want    time.Duration
	}{
		{1, 0, 7500 * time.Millisecond},
		{1, 0.5, 10 * time.Second},
		{1, 1, 12500 * time.Millisecond},
		{2, 0, 22500 * time.Millisecond},
		{3, 1, 112500 * time.Millisecond},
	}
	for _, c := range cases {
		got := rules.after(c.attempt, func() float64 { return c.unit })
		if got != c.want {
			t.Errorf("after(%d, %v) = %v, want %v", c.attempt, c.unit, got, c.want)
		}
	}
}

func TestADeliveryGetsFourAttemptsThenFails(t *testing.T) {
	rules := schedule{delays: []int{10, 30, 90}}
	if rules.maxAttempts() != 4 {
		t.Fatalf("maxAttempts = %d, want 4", rules.maxAttempts())
	}
	for attempt := 1; attempt <= 3; attempt++ {
		if rules.exhausted(attempt) {
			t.Fatalf("attempt %d shouldn't be the last", attempt)
		}
	}
	if !rules.exhausted(4) {
		t.Fatal("attempt 4 should be the last")
	}
	if !(schedule{}).exhausted(1) {
		t.Fatal("with no delays the first attempt should be the last")
	}
}

func TestTheClaimLeaseIsTwiceTheTimeoutButAtLeastAMinute(t *testing.T) {
	if got := claimFor(10 * time.Second); got != time.Minute {
		t.Fatalf("claimFor(10s) = %v", got)
	}
	if got := claimFor(45 * time.Second); got != 90*time.Second {
		t.Fatalf("claimFor(45s) = %v", got)
	}
}

func TestOnlyKnownEventsAreValid(t *testing.T) {
	if !Valid("connector.sync.failed") || Valid("webhook.test") || Valid("document.ready") {
		t.Fatal("event validity is wrong")
	}
	got := Supported([]string{"collection.created", "gone.event"})
	if len(got) != 1 || got[0] != "collection.created" {
		t.Fatalf("Supported = %v", got)
	}
}

func TestPayloadUsesNullForNoCollection(t *testing.T) {
	payload := Payload("collection.created", "", nil, time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC))
	if payload["collection"] != nil {
		t.Fatalf("collection = %v", payload["collection"])
	}
	if payload["timestamp"] != "2026-01-02T03:04:05.000006+00:00" {
		t.Fatalf("timestamp = %v", payload["timestamp"])
	}
	if data, ok := payload["data"].(map[string]any); !ok || len(data) != 0 {
		t.Fatalf("data = %v", payload["data"])
	}
}

func TestSanitizeRedactsSecretsAndCaps(t *testing.T) {
	got := Sanitize("failed with key sk-abcdefghijklmnop and Bearer " + strings.Repeat("x", 40))
	if strings.Contains(got, "sk-abcdefghijklmnop") || strings.Contains(got, strings.Repeat("x", 40)) {
		t.Fatalf("Sanitize left a secret: %q", got)
	}
	if got := Sanitize(strings.Repeat("é", 400)); len(got) > 500 {
		t.Fatalf("Sanitize kept %d bytes", len(got))
	}
}
