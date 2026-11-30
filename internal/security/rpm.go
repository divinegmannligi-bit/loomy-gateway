package security

import (
	"sync"
	"time"
)

// RPMLimiter enforces per-API-key sliding 60-second request rate limits.
type RPMLimiter struct {
	mu      sync.Mutex
	buckets map[int64][]time.Time
}

func NewRPMLimiter() *RPMLimiter {
	return &RPMLimiter{
		buckets: make(map[int64][]time.Time),
	}
}

// Allow checks and records one request for keyID if limit > 0.
// Returns (allowed, retryAfterSeconds).
func (l *RPMLimiter) Allow(keyID int64, limit int) (bool, int) {
	if limit <= 0 {
		return true, 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	cutoff := now.Add(-time.Minute)

	arr := l.buckets[keyID]
	pruned := arr[:0]
	for _, t := range arr {
		if t.After(cutoff) {
			pruned = append(pruned, t)
		}
	}
	if len(pruned) >= limit {
		l.buckets[keyID] = pruned
		retryAfter := int(pruned[0].Add(time.Minute).Sub(now).Seconds()) + 1
		if retryAfter < 1 {
			retryAfter = 1
		}
		return false, retryAfter
	}
	pruned = append(pruned, now)
	l.buckets[keyID] = pruned
	return true, 0
}
