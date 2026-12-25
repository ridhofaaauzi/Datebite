package middleware

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/datebite/backend/internal/platform/httpx"
)

type ipWindow struct {
	count   int
	resetAt time.Time
}

// RateLimit enforces a per-IP fixed-window request limit and returns HTTP 429 when exceeded.
func RateLimit(limit int, window time.Duration) func(http.Handler) http.Handler {
	var mu sync.Mutex
	clients := make(map[string]*ipWindow)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := clientIP(r)
			now := time.Now()

			mu.Lock()
			entry, exists := clients[ip]
			if !exists || now.After(entry.resetAt) {
				entry = &ipWindow{count: 1, resetAt: now.Add(window)}
				clients[ip] = entry
			} else {
				entry.count++
			}
			count := entry.count
			resetAt := entry.resetAt

			// Lazy cleanup if map grows large
			if len(clients) > 5000 {
				for k, v := range clients {
					if now.After(v.resetAt) {
						delete(clients, k)
					}
				}
			}
			mu.Unlock()

			if count > limit {
				retryAfter := int(time.Until(resetAt).Seconds())
				if retryAfter < 1 {
					retryAfter = 1
				}
				w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
				httpx.WriteError(w, http.StatusTooManyRequests, "RATE_LIMITED", "Terlalu banyak permintaan, silakan coba beberapa saat lagi", nil)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		first, _, _ := strings.Cut(xff, ",")
		if trimmed := strings.TrimSpace(first); trimmed != "" {
			return trimmed
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}
