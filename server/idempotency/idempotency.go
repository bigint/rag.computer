package idempotency

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/bigint/rag.computer/server/core"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/settings"
)

const (
	Header         = "Idempotency-Key"
	ReplayedHeader = "Idempotency-Key-Replayed"
	maxBody        = 64 << 10
	maxKey         = 255
	inFlightFor    = 60 * time.Second
	keepFor        = 24 * time.Hour
	settleTimeout  = 10 * time.Second
)

var (
	errInFlight = &httpapi.Error{Status: http.StatusConflict, Code: "idempotency_in_flight",
		Message: "A request with this Idempotency-Key is still running; retry shortly.", RetryAfter: inFlightFor}
	errMismatch = httpapi.ErrCode(http.StatusConflict, "idempotency_mismatch",
		"This Idempotency-Key was already used with a different request body.")
	errOneTime = httpapi.ErrCode(http.StatusConflict, "idempotency_one_time",
		"This Idempotency-Key already completed a request whose response can't be shown again.")
)

var oneTimeRoutes = []string{
	"/v1/admin/api-keys",
	"/v1/admin/mcp-servers",
	"/v1/admin/webhooks",
}

func Middleware(c *core.Core) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			given := strings.TrimSpace(r.Header.Get(Header))
			if given == "" || len(given) > maxKey || !applies(r) {
				next.ServeHTTP(w, r)
				return
			}
			body, fits, err := readSmallBody(r)
			if err != nil {
				httpapi.ErrUnreadable.Respond(w)
				return
			}
			if !fits {
				next.ServeHTTP(w, r)
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))
			ctx := r.Context()
			entry := entry{
				principal: principalKey(r, c.Settings.Strings(ctx, settings.TrustedProxies)),
				key:       keyHash(given, r.Method, r.URL.Path),
				method:    r.Method,
				path:      r.URL.Path,
				body:      bodyDigest(body),
			}
			ledger := ledger{store: c.Store}
			found, err := ledger.claim(ctx, entry)
			if err != nil {
				slog.Warn("idempotency: couldn't claim a key; serving without it", "error", err.Error())
				next.ServeHTTP(w, r)
				return
			}
			switch found.state {
			case stateInFlight:
				httpapi.WriteError(w, r, errInFlight)
				return
			case stateOneTime:
				httpapi.WriteError(w, r, errOneTime)
				return
			case stateMismatch:
				httpapi.WriteError(w, r, errMismatch)
				return
			case stateReplay:
				replay(w, found)
				return
			}
			out := &capture{ResponseWriter: w}
			finished := false
			defer func() {
				settleCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
				defer cancel()
				if err := ledger.settle(settleCtx, entry, out.result(finished), isOneTime(r)); err != nil {
					slog.Warn("idempotency: couldn't store the outcome", "error", err.Error())
				}
			}()
			next.ServeHTTP(out, r)
			finished = true
		})
	}
}

func applies(r *http.Request) bool {
	switch r.Method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
	default:
		return false
	}
	path := r.URL.Path
	if !strings.HasPrefix(path, "/v1/") || strings.HasPrefix(path, "/v1/auth") {
		return false
	}
	if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err == nil &&
		strings.HasPrefix(mediaType, "multipart/") {
		return false
	}
	return r.ContentLength <= maxBody
}

func isOneTime(r *http.Request) bool {
	if r.Method != http.MethodPost {
		return false
	}
	for _, route := range oneTimeRoutes {
		if r.URL.Path == route || strings.HasPrefix(r.URL.Path, route+"/") {
			return true
		}
	}
	return false
}

func readSmallBody(r *http.Request) ([]byte, bool, error) {
	if r.Body == nil || r.Body == http.NoBody {
		return []byte{}, true, nil
	}
	head, err := io.ReadAll(io.LimitReader(r.Body, maxBody+1))
	if err != nil {
		return nil, false, err
	}
	if len(head) > maxBody {
		r.Body = struct {
			io.Reader
			io.Closer
		}{io.MultiReader(bytes.NewReader(head), r.Body), r.Body}
		return nil, false, nil
	}
	return head, true, nil
}

func replay(w http.ResponseWriter, found record) {
	header := w.Header()
	if found.contentType != "" {
		header.Set("Content-Type", found.contentType)
	}
	header.Set(ReplayedHeader, "true")
	w.WriteHeader(found.status)
	_, _ = w.Write(found.response)
}
