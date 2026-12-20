package chat

import (
	"errors"
	"strings"
	"testing"
)

func collect(t *testing.T, body string) ([]string, error) {
	t.Helper()
	var deltas []string
	err := readStream(strings.NewReader(body), nil, func(delta string) error {
		deltas = append(deltas, delta)
		return nil
	})
	return deltas, err
}

func TestReadStreamYieldsContentDeltas(t *testing.T) {
	body := ": keep-alive\n\n" +
		"data: {\"choices\":[{\"delta\":{\"role\":\"assistant\"}}]}\n\n" +
		"data: {\"choices\":[{\"delta\":{\"content\":\"Hel\"}}]}\r\n\r\n" +
		"event: message\ndata:{\"choices\":[{\"delta\":{\"content\":\"lo\"}}]}\n\n" +
		"data: {\"choices\":[]}\n\n" +
		"data: [DONE]\n\n" +
		"data: {\"choices\":[{\"delta\":{\"content\":\"ignored\"}}]}\n\n"
	deltas, err := collect(t, body)
	if err != nil {
		t.Fatalf("readStream: %v", err)
	}
	if got := strings.Join(deltas, "|"); got != "Hel|lo" {
		t.Fatalf("deltas = %q, want %q", got, "Hel|lo")
	}
}

func TestReadStreamJoinsMultilineData(t *testing.T) {
	body := "data: {\"choices\":\ndata: [{\"delta\":{\"content\":\"x\"}}]}\n\n"
	deltas, err := collect(t, body)
	if err != nil || len(deltas) != 1 || deltas[0] != "x" {
		t.Fatalf("deltas = %q, err = %v", deltas, err)
	}
}

func TestReadStreamDispatchesTrailingEventWithoutBlankLine(t *testing.T) {
	deltas, err := collect(t, "data: {\"choices\":[{\"delta\":{\"content\":\"end\"}}]}")
	if err != nil || len(deltas) != 1 || deltas[0] != "end" {
		t.Fatalf("deltas = %q, err = %v", deltas, err)
	}
}

func TestReadStreamReportsProviderErrors(t *testing.T) {
	_, err := collect(t, "data: {\"error\":{\"message\":\"Incorrect API key provided\",\"code\":\"invalid_api_key\"}}\n\n")
	var pe *providerError
	if !errors.As(err, &pe) || !pe.auth {
		t.Fatalf("err = %v, want an auth providerError", err)
	}
	_, err = collect(t, "data: not json\n\n")
	if !errors.As(err, &pe) {
		t.Fatalf("err = %v, want a providerError", err)
	}
}

func TestReadStreamStopsWhenYieldFails(t *testing.T) {
	stop := errors.New("stop")
	err := readStream(strings.NewReader("data: {\"choices\":[{\"delta\":{\"content\":\"a\"}}]}\n\n"+
		"data: {\"choices\":[{\"delta\":{\"content\":\"b\"}}]}\n\n"), nil,
		func(string) error { return stop })
	if !errors.Is(err, stop) {
		t.Fatalf("err = %v, want stop", err)
	}
}

func TestProviderErrorFromStatus(t *testing.T) {
	pe := providerErrorFrom(401, []byte(`{"error":{"message":"bad key"}}`))
	if !pe.auth || pe.message != "The chat provider answered with HTTP 401: bad key." {
		t.Fatalf("got %+v", pe)
	}
	pe = providerErrorFrom(429, []byte("slow down"))
	if pe.auth || pe.message != "The chat provider answered with HTTP 429: slow down." {
		t.Fatalf("got %+v", pe)
	}
}

func TestRedactHidesKeys(t *testing.T) {
	got := redact("bad key sk-abcdefghijklmnop and api_key=" + strings.Repeat("x", 45))
	if strings.Contains(got, "sk-abc") || strings.Contains(got, strings.Repeat("x", 45)) {
		t.Fatalf("redact left a secret: %q", got)
	}
}
