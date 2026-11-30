package security

import (
	"sync"
	"time"
)

// LoginLimiter protects admin login against brute-force attacks by IP and username.
type LoginLimiter struct {
	mu          sync.Mutex
	maxAttempts int
	window      time.Duration
	lockout     time.Duration
	entries     map[string]*attemptState
}

type attemptState struct {
	failures    []time.Time
	lockedUntil time.Time
}

func NewLoginLimiter(maxAttempts int, window, lockout time.Duration) *LoginLimiter {
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
	if window <= 0 {
		window = 15 * time.Minute
	}
	if lockout <= 0 {
		lockout = 15 * time.Minute
	}
	return &LoginLimiter{
		maxAttempts: maxAttempts,
		window:      window,
		lockout:     lockout,
		entries:     make(map[string]*attemptState),
	}
}

// Check returns (allowed, retryAfterSeconds).
func (l *LoginLimiter) Check(keys ...string) (bool, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	maxRetry := 0
	for _, k := range keys {
		if k == "" {
			continue
		}
		st, ok := l.entries[k]
		if !ok {
			continue
		}
		if st.lockedUntil.After(now) {
			sec := int(st.lockedUntil.Sub(now).Seconds()) + 1
			if sec > maxRetry {
				maxRetry = sec
			}
		}
	}
	return maxRetry == 0, maxRetry
}

// RecordFailure records a failed login attempt for the given keys and locks if threshold reached.
func (l *LoginLimiter) RecordFailure(keys ...string) (remaining int, lockedSec int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	cutoff := now.Add(-l.window)

	// Opportunistic GC when table grows
	if len(l.entries) > 2048 {
		for k, st := range l.entries {
			if !st.lockedUntil.After(now) {
				pruned := st.failures[:0]
				for _, t := range st.failures {
					if t.After(cutoff) {
						pruned = append(pruned, t)
					}
				}
				if len(pruned) == 0 {
					delete(l.entries, k)
				} else {
					st.failures = pruned
				}
			}
		}
	}

	remaining = l.maxAttempts
	for _, k := range keys {
		if k == "" {
			continue
		}
		st, ok := l.entries[k]
		if !ok {
			st = &attemptState{}
			l.entries[k] = st
		}
		pruned := st.failures[:0]
		for _, t := range st.failures {
			if t.After(cutoff) {
				pruned = append(pruned, t)
			}
		}
		pruned = append(pruned, now)
		st.failures = pruned
		rem := l.maxAttempts - len(pruned)
		if rem < 0 {
			rem = 0
		}
		if rem < remaining {
			remaining = rem
		}
		if len(pruned) >= l.maxAttempts {
			st.lockedUntil = now.Add(l.lockout)
			st.failures = nil
			lockedSec = int(l.lockout.Seconds())
		}
	}
	return remaining, lockedSec
}

// Reset clears failure history after a successful login.
func (l *LoginLimiter) Reset(keys ...string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, k := range keys {
		delete(l.entries, k)
	}
}
