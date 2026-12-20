package webhooks

import (
	"math/rand/v2"
	"time"
)

const jitterFraction = 0.25

const minClaim = 60 * time.Second

type schedule struct {
	delays []int
}

func (s schedule) maxAttempts() int {
	return len(s.delays) + 1
}

func (s schedule) exhausted(attempt int) bool {
	return attempt >= s.maxAttempts()
}

func (s schedule) after(attempt int, unit func() float64) time.Duration {
	base := float64(s.delays[attempt-1])
	offset := base * jitterFraction * (2*unit() - 1)
	return time.Duration((base + offset) * float64(time.Second))
}

func jitter() float64 {
	return rand.Float64()
}

func claimFor(timeout time.Duration) time.Duration {
	return max(2*timeout, minClaim)
}
