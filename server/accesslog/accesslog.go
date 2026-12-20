package accesslog

import (
	"context"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/bigint/rag.computer/server/audit"
	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/core"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/store"
)

const (
	queueSize    = 5000
	batchSize    = 100
	flushEvery   = 250 * time.Millisecond
	writeTimeout = 10 * time.Second
	maxUserAgent = 512
)

type Log struct {
	core     *core.Core
	queue    chan row
	dropped  atomic.Int64
	reported int64
}

func New(c *core.Core) *Log {
	return &Log{core: c, queue: make(chan row, queueSize)}
}

func (l *Log) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		kind, ok := classify(r.Method, r.URL.Path)
		if !ok {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		createdAt := store.Now()
		ip := audit.ResolveClientIP(r, l.core.Settings.Strings(r.Context(), settings.TrustedProxies))
		n := &note{}
		r = r.WithContext(context.WithValue(r.Context(), noteKey{}, n))
		out := &recorder{ResponseWriter: w}
		finished := false
		defer func() {
			status := out.status
			if status == 0 {
				status = http.StatusOK
				if !finished {
					status = http.StatusInternalServerError
				}
			}
			l.enqueue(l.build(r, kind, n, status, time.Since(start), createdAt, ip))
		}()
		next.ServeHTTP(out, r)
		finished = true
	})
}

func (l *Log) build(r *http.Request, kind kind, n *note, status int, elapsed time.Duration, createdAt time.Time, ip string) row {
	annotation := n.snapshot()
	metadata := map[string]any{"route": kind.route}
	for key, value := range annotation.Metadata {
		metadata[key] = value
	}
	out := row{
		action:         first(annotation.Action, kind.action),
		resourceType:   first(annotation.ResourceType, kind.resourceType),
		resourceID:     first(annotation.ResourceID, kind.collection),
		collectionName: first(annotation.CollectionName, kind.collection),
		method:         r.Method,
		path:           r.URL.Path,
		route:          kind.route,
		status:         status,
		latencyMs:      roundTo(float64(elapsed.Microseconds())/1000, 2),
		requestID:      r.Header.Get(httpapi.RequestIDHeader),
		metadata:       encodeMetadata(safeMetadata(metadata, 0)),
		ip:             ip,
		userAgent:      clip(r.UserAgent(), maxUserAgent),
		createdAt:      createdAt,
	}
	if token, ok := auth.BearerToken(r); ok {
		out.keyDigest = auth.Digest(token)
	} else if token, ok := auth.SessionToken(r); ok {
		out.sessionDigest = auth.Digest(token)
	}
	return out
}

func (l *Log) enqueue(entry row) {
	select {
	case l.queue <- entry:
	default:
		l.dropped.Add(1)
	}
}

func (l *Log) Run(ctx context.Context) {
	ticker := time.NewTicker(flushEvery)
	defer ticker.Stop()
	batch := make([]row, 0, batchSize)
	for {
		select {
		case <-ctx.Done():
			l.drain(batch)
			return
		case entry := <-l.queue:
			batch = append(batch, entry)
			if len(batch) >= batchSize {
				l.write(ctx, batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				l.write(ctx, batch)
				batch = batch[:0]
			}
			l.reportDrops()
		}
	}
}

func (l *Log) drain(batch []row) {
	for {
		select {
		case entry := <-l.queue:
			batch = append(batch, entry)
			if len(batch) >= batchSize {
				l.write(context.Background(), batch)
				batch = batch[:0]
			}
		default:
			if len(batch) > 0 {
				l.write(context.Background(), batch)
			}
			l.reportDrops()
			return
		}
	}
}

func (l *Log) reportDrops() {
	total := l.dropped.Load()
	if total == l.reported {
		return
	}
	slog.Warn("access log: dropped rows; the queue was full", "dropped", total-l.reported, "total_dropped", total)
	l.reported = total
}

func (l *Log) Dropped() int64 {
	return l.dropped.Load()
}

func first(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
