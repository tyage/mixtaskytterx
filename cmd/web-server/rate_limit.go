package main

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultRateLimitRequests = 60
	defaultRateLimitWindow   = time.Minute
)

type rateLimitWindow struct {
	startedAt time.Time
	requests  int
}

type rateLimiter struct {
	mu          sync.Mutex
	clients     map[string]rateLimitWindow
	limit       int
	window      time.Duration
	lastCleanup time.Time
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{
		clients:     make(map[string]rateLimitWindow),
		limit:       limit,
		window:      window,
		lastCleanup: time.Now(),
	}
}

func (l *rateLimiter) allow(key string) bool {
	now := time.Now()

	l.mu.Lock()
	defer l.mu.Unlock()

	if now.Sub(l.lastCleanup) >= l.window {
		for clientKey, clientWindow := range l.clients {
			if now.Sub(clientWindow.startedAt) >= l.window {
				delete(l.clients, clientKey)
			}
		}
		l.lastCleanup = now
	}

	clientWindow, exists := l.clients[key]
	if !exists || now.Sub(clientWindow.startedAt) >= l.window {
		l.clients[key] = rateLimitWindow{
			startedAt: now,
			requests:  1,
		}
		return true
	}

	if clientWindow.requests >= l.limit {
		return false
	}

	clientWindow.requests++
	l.clients[key] = clientWindow
	return true
}

func requestIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

func rateLimitAPI(limiter *rateLimiter, next http.Handler) http.Handler {
	retryAfter := strconv.Itoa(int(limiter.window.Seconds()))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") && !limiter.allow(requestIP(r)) {
			w.Header().Set("Retry-After", retryAfter)
			http.Error(w, "Too many requests", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}
