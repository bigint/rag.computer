package embed

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"math"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/bigint/rag.computer/server/catalog"
)

const (
	minLimit      = 1.0
	decreaseGuard = time.Second
)

type limiter struct {
	mu            sync.Mutex
	limit         float64
	inflight      int
	lastDecrease  time.Time
	cooldownUntil time.Time
	wake          chan struct{}
}

func newLimiter(ceiling int) *limiter {
	return &limiter{limit: max(float64(ceiling), minLimit), wake: make(chan struct{})}
}

func (l *limiter) slots(ceiling int) int {
	return max(int(math.Floor(min(l.limit, float64(max(ceiling, 1))))), 1)
}

func (l *limiter) acquire(ctx context.Context, ceiling func() int) error {
	for {
		l.mu.Lock()
		now := time.Now()
		if wait := l.cooldownUntil.Sub(now); wait > 0 {
			l.mu.Unlock()
			jitter := time.Duration(rand.Int64N(int64(cooldownJitter)))
			if !sleep(ctx, min(wait+jitter, maxRateLimitDelay)) {
				return ctx.Err()
			}
			continue
		}
		if l.inflight < l.slots(ceiling()) {
			l.inflight++
			l.mu.Unlock()
			return nil
		}
		wake := l.wake
		l.mu.Unlock()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-wake:
		}
	}
}

func (l *limiter) notify() {
	close(l.wake)
	l.wake = make(chan struct{})
}

func (l *limiter) succeeded(ceiling int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.inflight = max(l.inflight-1, 0)
	l.limit = min(l.limit+1/l.limit, float64(max(ceiling, 1)))
	l.notify()
}

func (l *limiter) failed() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.inflight = max(l.inflight-1, 0)
	l.notify()
}

func (l *limiter) rateLimited(delay time.Duration) (float64, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.inflight = max(l.inflight-1, 0)
	now := time.Now()
	until := now.Add(min(max(delay+cooldownPadding, cooldownPadding), maxRateLimitDelay))
	if until.After(l.cooldownUntil) {
		l.cooldownUntil = until
	}
	changed := false
	if now.Sub(l.lastDecrease) > decreaseGuard {
		l.limit = max(l.limit*0.5, minLimit)
		l.lastDecrease = now
		changed = true
	}
	l.notify()
	return l.limit, changed
}

type limiters struct {
	mu  sync.Mutex
	all map[string]*limiter
}

func (ls *limiters) get(digest string, ceiling int) *limiter {
	ls.mu.Lock()
	defer ls.mu.Unlock()
	if ls.all == nil {
		ls.all = map[string]*limiter{}
	}
	l, ok := ls.all[digest]
	if !ok {
		l = newLimiter(ceiling)
		ls.all[digest] = l
	}
	return l
}

func limiterDigest(id catalog.Embedding) string {
	sum := sha256.Sum256([]byte(id.Provider + "\x00" + id.Model + "\x00" + id.BaseURL + "\x00" + id.APIKey))
	return hex.EncodeToString(sum[:12])
}

func (s *Service) gated(ctx context.Context, id catalog.Embedding, call func(context.Context) ([][]float32, error)) ([][]float32, error) {
	ceiling := func() int { return s.concurrency(ctx) }
	l := s.limiters.get(limiterDigest(id), ceiling())
	if err := l.acquire(ctx, ceiling); err != nil {
		return nil, err
	}
	vectors, err := call(ctx)
	switch {
	case err == nil:
		l.succeeded(ceiling())
	case isRateLimited(err):
		limit, changed := l.rateLimited(rateLimitDelay(err, time.Second))
		if changed {
			slog.Warn("embed: rate limited, lowering concurrency", "provider", id.Provider, "model", id.Model,
				"limit", math.Round(limit*100)/100)
		}
	default:
		l.failed()
	}
	return vectors, err
}

func sleep(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
