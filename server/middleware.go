package main

import (
	"cmp"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/bigint/rag.computer/server/config"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/settings"
)

const hstsValue = "max-age=63072000; includeSubDomains"

const maxRequestID = 128

const corsAllowHeaders = "authorization, content-type, idempotency-key"

const corsAllowMethods = "GET, POST, PUT, PATCH, DELETE, OPTIONS"

const corsMaxAge = "600"

type site struct {
	host  string
	https bool
}

func siteChecks(next http.Handler, cfg config.Config, runtime *settings.Settings) http.Handler {
	s := site{host: cfg.URL.Hostname(), https: cfg.HTTPS}
	handler := cors(runtime, next)
	handler = hsts(s, handler)
	handler = checkHost(s, handler)
	handler = noSniff(handler)
	return logRequests(handler)
}

type loggedResponse struct {
	http.ResponseWriter
	status int
	log    func(status int)
}

func (l *loggedResponse) WriteHeader(status int) {
	if l.status == 0 && (status >= 200 || status == http.StatusSwitchingProtocols) {
		l.status = status
		if status == http.StatusSwitchingProtocols {
			l.log(status)
		}
	}
	l.ResponseWriter.WriteHeader(status)
}

func (l *loggedResponse) Write(data []byte) (int, error) {
	if l.status == 0 {
		l.status = http.StatusOK
	}
	return l.ResponseWriter.Write(data)
}

func (l *loggedResponse) Flush() {
	if l.status == 0 {
		l.status = http.StatusOK
	}
	_ = http.NewResponseController(l.ResponseWriter).Flush()
}

func (l *loggedResponse) Unwrap() http.ResponseWriter {
	return l.ResponseWriter
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		id := requestID(r.Header.Get(httpapi.RequestIDHeader))
		r.Header.Set(httpapi.RequestIDHeader, id)
		w.Header().Set(httpapi.RequestIDHeader, id)
		if isHealthCheck(r) {
			next.ServeHTTP(w, r)
			return
		}
		method := r.Method
		path := r.URL.EscapedPath()
		out := &loggedResponse{ResponseWriter: w, log: func(status int) {
			slog.Info("request",
				"request_id", id,
				"method", method,
				"path", path,
				"status", status,
				"duration", time.Since(start).String())
		}}
		next.ServeHTTP(out, r)
		if out.status != http.StatusSwitchingProtocols {
			out.log(cmp.Or(out.status, http.StatusOK))
		}
	})
}

func requestID(given string) string {
	if given != "" && len(given) <= maxRequestID && isPrintable(given) {
		return given
	}
	var bytes [16]byte
	_, _ = rand.Read(bytes[:])
	return hex.EncodeToString(bytes[:])
}

func isPrintable(text string) bool {
	for i := range len(text) {
		if text[i] < 0x21 || text[i] > 0x7e {
			return false
		}
	}
	return true
}

func noSniff(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}

func checkHost(s site, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		allowed := isHealthCheck(r) || strings.EqualFold((&url.URL{Host: r.Host}).Hostname(), s.host)
		if !allowed {
			httpapi.ErrMessage(http.StatusForbidden, "That host name isn't this bigRAG's address.").Respond(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func hsts(s site, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.https && !isHealthCheck(r) {
			w.Header().Set("Strict-Transport-Security", hstsValue)
		}
		next.ServeHTTP(w, r)
	})
}

func cors(runtime *settings.Settings, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			next.ServeHTTP(w, r)
			return
		}
		header := w.Header()
		header.Add("Vary", "Origin")
		allowed := runtime.Strings(r.Context(), settings.CORSOrigins)
		explicit := slices.ContainsFunc(allowed, func(entry string) bool {
			return strings.EqualFold(strings.TrimRight(entry, "/"), origin)
		})
		wildcard := slices.Contains(allowed, "*")
		if !explicit && !wildcard {
			next.ServeHTTP(w, r)
			return
		}
		if explicit {
			header.Set("Access-Control-Allow-Origin", origin)
			header.Set("Access-Control-Allow-Credentials", "true")
		} else {
			header.Set("Access-Control-Allow-Origin", "*")
		}
		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			header.Set("Access-Control-Allow-Methods", corsAllowMethods)
			header.Set("Access-Control-Allow-Headers", corsAllowHeaders)
			header.Set("Access-Control-Max-Age", corsMaxAge)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		header.Set("Access-Control-Expose-Headers", httpapi.RequestIDHeader+", Retry-After")
		next.ServeHTTP(w, r)
	})
}

func isHealthCheck(r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	path := r.URL.Path
	return path == "/up" || path == "/health" || strings.HasPrefix(path, "/health/")
}
