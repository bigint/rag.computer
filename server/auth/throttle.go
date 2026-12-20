package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"
)

const throttlePruneAt = 10000

type Throttle struct {
	max    int
	window time.Duration

	mu      sync.Mutex
	entries map[string]*failures
}

type failures struct {
	count int
	since time.Time
}

func NewThrottle(max int, window time.Duration) *Throttle {
	return &Throttle{max: max, window: window, entries: map[string]*failures{}}
}

func ThrottleKey(parts ...string) string {
	hash := sha256.New()
	for _, part := range parts {
		hash.Write([]byte(part))
		hash.Write([]byte{0})
	}
	return hex.EncodeToString(hash.Sum(nil))
}

func (t *Throttle) Wait(key string) time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	entry, ok := t.entries[key]
	if !ok {
		return 0
	}
	left := t.window - time.Since(entry.since)
	if left <= 0 {
		delete(t.entries, key)
		return 0
	}
	if entry.count < t.max {
		return 0
	}
	return left
}

func (t *Throttle) Fail(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	entry, ok := t.entries[key]
	if !ok || now.Sub(entry.since) >= t.window {
		if len(t.entries) >= throttlePruneAt {
			t.prune(now)
		}
		t.entries[key] = &failures{count: 1, since: now}
		return
	}
	entry.count++
}

func (t *Throttle) Clear(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.entries, key)
}

func (t *Throttle) prune(now time.Time) {
	for key, entry := range t.entries {
		if now.Sub(entry.since) >= t.window {
			delete(t.entries, key)
		}
	}
}
