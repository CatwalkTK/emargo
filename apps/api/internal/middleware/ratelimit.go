package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const window = 10 * time.Minute
const maxRequests = 10

type entry struct {
	count   int
	resetAt time.Time
}

type RateLimiter struct {
	mu   sync.Mutex
	hits map[string]*entry
}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{hits: make(map[string]*entry)}
}

func (rl *RateLimiter) Allow(key string) (ok bool, retryAfterSec int) {
	now := time.Now()
	rl.mu.Lock()
	defer rl.mu.Unlock()

	e, exists := rl.hits[key]
	if !exists || now.After(e.resetAt) {
		rl.hits[key] = &entry{count: 1, resetAt: now.Add(window)}
		return true, 0
	}
	if e.count >= maxRequests {
		return false, int(e.resetAt.Sub(now).Seconds()) + 1
	}
	e.count++
	return true, 0
}

func ClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
