package ingest

import (
	"errors"
	"math"
	"math/rand/v2"
	"regexp"
	"time"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/convert"
	"github.com/bigint/rag.computer/server/embed"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/storage"
	"github.com/bigint/rag.computer/server/urlsafe"
)

var errCancelled = errors.New("Ingestion was cancelled.")

const (
	messageLimit        = 500
	genericFailure      = "Ingestion failed."
	internalFailure     = "Ingestion hit an internal error."
	retryCeilingSeconds = 30
	jitterCeiling       = 10
)

type permanentError struct {
	message string
	err     error
}

func (e *permanentError) Error() string {
	return e.message
}

func (e *permanentError) Unwrap() error {
	return e.err
}

func permanent(message string, err error) error {
	return &permanentError{message: message, err: err}
}

func isPermanent(err error) bool {
	var own *permanentError
	var dimension *embed.DimensionError
	var api *httpapi.Error
	switch {
	case errors.As(err, &own), convert.IsPermanent(err), errors.As(err, &dimension), errors.As(err, &api),
		errors.Is(err, embed.ErrCountMismatch), errors.Is(err, embed.ErrNonFinite),
		errors.Is(err, embed.ErrMissingBaseURL), errors.Is(err, embed.ErrUnknownProvider),
		errors.Is(err, storage.ErrNotFound), errors.Is(err, storage.ErrInvalidKey),
		urlsafe.IsUnsafe(err):
		return true
	}
	return false
}

func publicMessage(err error) string {
	var own *permanentError
	var transient *convert.TransientError
	var failed *convert.PermanentError
	var dimension *embed.DimensionError
	var provider *embed.ProviderError
	var api *httpapi.Error
	var unsafe *urlsafe.Error
	switch {
	case err == nil:
		return genericFailure
	case errors.As(err, &own):
		return own.message
	case errors.As(err, &failed):
		return failed.Message
	case errors.As(err, &transient):
		return transient.Message
	case errors.As(err, &dimension):
		return dimension.Error()
	case errors.As(err, &provider):
		return provider.Error()
	case errors.As(err, &api):
		return api.Message
	case errors.As(err, &unsafe):
		return unsafe.Message
	case errors.Is(err, embed.ErrCountMismatch), errors.Is(err, embed.ErrNonFinite),
		errors.Is(err, embed.ErrMissingBaseURL), errors.Is(err, embed.ErrUnknownProvider),
		errors.Is(err, catalog.ErrNotFound), errors.Is(err, errCancelled):
		return rootMessage(err)
	}
	return internalFailure
}

func rootMessage(err error) string {
	for _, known := range []error{embed.ErrCountMismatch, embed.ErrNonFinite, embed.ErrMissingBaseURL,
		embed.ErrUnknownProvider, catalog.ErrNotFound, errCancelled} {
		if errors.Is(err, known) {
			return known.Error()
		}
	}
	return internalFailure
}

var (
	secretPattern     = regexp.MustCompile(`sk-ant-[A-Za-z0-9_-]{8,}|sk-[A-Za-z0-9_-]{8,}|AIza[0-9A-Za-z_-]{20,}`)
	contextualPattern = regexp.MustCompile(`(?i)(api[_-]?key|authorization|bearer)(["'\s:=]+)([A-Za-z0-9_\-]{40,})`)
)

func redact(text string) string {
	text = secretPattern.ReplaceAllString(text, "[REDACTED]")
	return contextualPattern.ReplaceAllString(text, "${1}${2}[REDACTED]")
}

func sanitize(text string) string {
	return truncateRunes(redact(text), messageLimit)
}

func truncateRunes(text string, limit int) string {
	count := 0
	for i := range text {
		if count == limit {
			return text[:i]
		}
		count++
	}
	return text
}

func retryDelay(attempt int, jitter float64) time.Duration {
	base := math.Min(math.Pow(2, float64(attempt)), retryCeilingSeconds)
	spread := math.Min(math.Pow(2, float64(attempt)), jitterCeiling)
	return time.Duration((base + jitter*spread) * float64(time.Second))
}

func randomJitter() float64 {
	return rand.Float64()
}
