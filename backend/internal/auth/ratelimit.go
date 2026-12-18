package auth

import (
	"sync"
	"time"
)

type attemptWindow struct {
	count   int
	resetAt time.Time
}

// RateLimiter limits repeated requests per key within a sliding/fixed window.
type RateLimiter struct {
	mu       sync.Mutex
	attempts map[string]*attemptWindow
	max      int
	window   time.Duration
}

// NewRateLimiter creates an in-memory rate limiter.
func NewRateLimiter(maxAttempts int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		attempts: make(map[string]*attemptWindow),
		max:      maxAttempts,
		window:   window,
	}
	go rl.cleanupLoop()
	return rl
}

// Allow checks whether key can proceed and increments its counter.
func (r *RateLimiter) Allow(key string) bool {
	now := time.Now()
	r.mu.Lock()
	defer r.mu.Unlock()

	entry, ok := r.attempts[key]
	if !ok || now.After(entry.resetAt) {
		r.attempts[key] = &attemptWindow{
			count:   1,
			resetAt: now.Add(r.window),
		}
		return true
	}
	if entry.count >= r.max {
		return false
	}
	entry.count++
	return true
}

// Reset clears attempts for a key after successful authentication.
func (r *RateLimiter) Reset(key string) {
	r.mu.Lock()
	delete(r.attempts, key)
	r.mu.Unlock()
}

func (r *RateLimiter) cleanupLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		r.mu.Lock()
		for k, v := range r.attempts {
			if now.After(v.resetAt) {
				delete(r.attempts, k)
			}
		}
		r.mu.Unlock()
	}
}
