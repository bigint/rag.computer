package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/bigint/rag.computer/server/embed"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
)

const (
	readinessFreshFor = 5 * time.Second
	checkTimeout      = 5 * time.Second
	doclingTimeout    = 2 * time.Second
	embedTimeout      = 10 * time.Second
)

var readinessCache struct {
	mu      sync.Mutex
	at      time.Time
	value   model.Readiness
	healthy bool
}

var doclingClient = &http.Client{Timeout: doclingTimeout}

func (s *AppState) healthRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "GET /health", Handler: s.handleHealth},
		{Pattern: "GET /health/ready", Handler: s.handleReadiness},
	}
}

func (s *AppState) handleHealth(w http.ResponseWriter, r *http.Request) error {
	return httpapi.WriteJSON(w, http.StatusOK, model.Health{Status: "ok", Version: s.Core.Config.Version})
}

func (s *AppState) handleReadiness(w http.ResponseWriter, r *http.Request) error {
	readiness, healthy := s.readiness(r.Context())
	status := http.StatusOK
	if !healthy {
		status = http.StatusServiceUnavailable
	}
	w.Header().Set("Cache-Control", "no-store")
	return httpapi.WriteJSON(w, status, readiness)
}

func (s *AppState) readiness(ctx context.Context) (model.Readiness, bool) {
	readinessCache.mu.Lock()
	defer readinessCache.mu.Unlock()
	if !readinessCache.at.IsZero() && time.Since(readinessCache.at) < readinessFreshFor {
		return readinessCache.value, readinessCache.healthy
	}
	value, healthy := s.checkReadiness(context.WithoutCancel(ctx))
	readinessCache.at = time.Now()
	readinessCache.value = value
	readinessCache.healthy = healthy
	return value, healthy
}

func (s *AppState) checkReadiness(ctx context.Context) (model.Readiness, bool) {
	out := model.Readiness{Version: s.Core.Config.Version}
	var wg sync.WaitGroup
	wg.Go(func() {
		checkCtx, cancel := context.WithTimeout(ctx, checkTimeout)
		defer cancel()
		if err := s.Core.Store.Ping(checkCtx); err != nil {
			out.PostgresError = errorCategory(err)
			return
		}
		out.Postgres = true
	})
	wg.Go(func() {
		checkCtx, cancel := context.WithTimeout(ctx, checkTimeout)
		defer cancel()
		about, err := s.Core.Store.About(checkCtx)
		switch {
		case err != nil:
			out.VectorStoreError = errorCategory(err)
		case about.VectorVersion == "":
			out.VectorStoreError = "misconfigured"
		default:
			out.VectorStore = true
			out.VectorStoreVersion = about.VectorVersion
		}
	})
	wg.Go(func() {
		if err := s.checkDocling(ctx); err != nil {
			out.DoclingError = errorCategory(err)
			return
		}
		out.Docling = true
	})
	wg.Go(func() {
		s.checkEmbedding(ctx, &out)
	})
	wg.Wait()
	healthy := out.Postgres && out.VectorStore && out.Docling && (out.Embedding == nil || *out.Embedding)
	out.Status = model.ReadinessOK
	if !healthy {
		out.Status = model.ReadinessDegraded
	}
	return out, healthy
}

func (s *AppState) checkDocling(ctx context.Context) error {
	checkCtx, cancel := context.WithTimeout(ctx, doclingTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(checkCtx, http.MethodGet, s.Core.Config.DoclingURL+"/ready", nil)
	if err != nil {
		return err
	}
	if key := s.Core.Config.DoclingAPIKey; key != "" {
		request.Header.Set("X-Api-Key", key)
	}
	response, err := doclingClient.Do(request)
	if err != nil {
		return err
	}
	response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return errors.New("docling-serve is unreachable: status " + response.Status)
	}
	return nil
}

func (s *AppState) checkEmbedding(ctx context.Context, out *model.Readiness) {
	probeCtx, cancel := context.WithTimeout(ctx, embedTimeout)
	defer cancel()
	source, err := s.Embed.Probe(probeCtx)
	if errors.Is(err, embed.ErrNoProbeTarget) {
		out.EmbeddingError = "not_configured"
		return
	}
	out.EmbeddingSource = source
	ok := err == nil
	if err != nil {
		var probe *embed.ProbeError
		if errors.As(err, &probe) {
			out.EmbeddingError = probe.Category
		} else {
			out.EmbeddingError = errorCategory(err)
		}
	}
	out.Embedding = &ok
}

func errorCategory(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	text := strings.ToLower(err.Error())
	contains := func(words ...string) bool {
		for _, word := range words {
			if strings.Contains(text, word) {
				return true
			}
		}
		return false
	}
	switch {
	case contains("not configured", "not_configured"):
		return "not_configured"
	case contains("401", "403", "unauthor", "invalid api key", "invalid_api_key"):
		return "auth_failed"
	case contains("429", "rate", "quota"):
		return "rate_limited"
	case contains("timeout", "timed out", "deadline"):
		return "timeout"
	case contains("connection", "network", "unreachable", "dns", "no such host", "refused"):
		return "unreachable"
	case contains("missing", "misconfigured", "invalid url"):
		return "misconfigured"
	}
	return "unknown"
}
