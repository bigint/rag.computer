package accesslog

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"net/http"
	"slices"
	"sync"
	"unicode/utf8"
)

type Annotation struct {
	Action         string
	ResourceType   string
	ResourceID     string
	CollectionName string
	Metadata       map[string]any
}

type noteKey struct{}

type note struct {
	mu         sync.Mutex
	annotation Annotation
}

func Annotate(ctx context.Context, a Annotation) {
	n, ok := ctx.Value(noteKey{}).(*note)
	if !ok {
		return
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	current := &n.annotation
	current.Action = first(a.Action, current.Action)
	current.ResourceType = first(a.ResourceType, current.ResourceType)
	current.ResourceID = first(a.ResourceID, current.ResourceID)
	current.CollectionName = first(a.CollectionName, current.CollectionName)
	if len(a.Metadata) > 0 {
		if current.Metadata == nil {
			current.Metadata = map[string]any{}
		}
		maps.Copy(current.Metadata, a.Metadata)
	}
}

func (n *note) snapshot() Annotation {
	n.mu.Lock()
	defer n.mu.Unlock()
	out := n.annotation
	out.Metadata = maps.Clone(n.annotation.Metadata)
	return out
}

func QueryFingerprint(query string) map[string]any {
	sum := sha256.Sum256([]byte(query))
	return map[string]any{
		"query_hash":   hex.EncodeToString(sum[:])[:24],
		"query_length": utf8.RuneCountInString(query),
	}
}

func FilterSummary(filters map[string]any) map[string]any {
	if len(filters) == 0 {
		return map[string]any{"has_filters": false, "filter_keys": []string{}}
	}
	keys := slices.Sorted(maps.Keys(filters))
	if len(keys) > 20 {
		keys = keys[:20]
	}
	return map[string]any{"has_filters": true, "filter_keys": keys}
}

type recorder struct {
	http.ResponseWriter
	status int
}

func (r *recorder) WriteHeader(status int) {
	if r.status == 0 && status >= 200 {
		r.status = status
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *recorder) Write(data []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(data)
}

func (r *recorder) Flush() {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	_ = http.NewResponseController(r.ResponseWriter).Flush()
}

func (r *recorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}
