package embed

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	maxRateLimitDelay = 60 * time.Second
	cooldownPadding   = 100 * time.Millisecond
	cooldownJitter    = 250 * time.Millisecond
)

var tryAgainIn = regexp.MustCompile(`(?i)try again in ([0-9]+(?:\.[0-9]+)?)\s*(ms|milliseconds?|s|sec|secs|seconds?)`)

func retryAfter(header http.Header, body string, now time.Time) (time.Duration, bool) {
	if header != nil {
		if raw := strings.TrimSpace(header.Get("retry-after-ms")); raw != "" {
			if ms, err := strconv.ParseFloat(raw, 64); err == nil {
				return max(0, time.Duration(ms*float64(time.Millisecond))), true
			}
		}
		if raw := strings.TrimSpace(header.Get("Retry-After")); raw != "" {
			if seconds, err := strconv.ParseFloat(raw, 64); err == nil {
				return max(0, time.Duration(seconds*float64(time.Second))), true
			}
			if at, err := http.ParseTime(raw); err == nil {
				return max(0, at.Sub(now)), true
			}
		}
	}
	match := tryAgainIn.FindStringSubmatch(body)
	if match == nil {
		return 0, false
	}
	amount, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return 0, false
	}
	if strings.HasPrefix(strings.ToLower(match[2]), "m") {
		return time.Duration(amount * float64(time.Millisecond)), true
	}
	return time.Duration(amount * float64(time.Second)), true
}

func rateLimitDelay(err error, fallback time.Duration) time.Duration {
	delay := fallback
	var perr *ProviderError
	if errors.As(err, &perr) {
		if found, ok := retryAfter(perr.Header, perr.Body, time.Now()); ok {
			delay = found
		}
	}
	return min(max(delay, 0), maxRateLimitDelay)
}

func isRateLimited(err error) bool {
	var perr *ProviderError
	return errors.As(err, &perr) && perr.RateLimited()
}
