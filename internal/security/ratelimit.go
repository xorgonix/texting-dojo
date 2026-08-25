package security

import (
	"sync"
	"time"
)

// RateLimiter is an in-memory sliding window rate limiter keyed by arbitrary
// user identifiers. It is safe for concurrent use.
type RateLimiter struct {
	mu      sync.Mutex
	window  time.Duration
	limit   int
	entries map[string][]time.Time
	now     func() time.Time
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		window:  window,
		limit:   limit,
		entries: make(map[string][]time.Time),
		now:     time.Now,
	}
}

// Allow reports whether the given key may perform one more action within the
// configured sliding window. Expired entries are pruned lazily.
func (r *RateLimiter) Allow(key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := r.now()
	cutoff := now.Add(-r.window)

	recent := r.entries[key][:0]
	for _, ts := range r.entries[key] {
		if ts.After(cutoff) {
			recent = append(recent, ts)
		}
	}

	if len(recent) >= r.limit {
		r.entries[key] = recent
		return false
	}

	r.entries[key] = append(recent, now)
	return true
}
