package server

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// authRateLimiter tracks failed authentication attempts per IP address.
type authRateLimiter struct {
	mu       sync.Mutex
	attempts map[string][]time.Time
	window   time.Duration
	maxFails int
}

func newAuthRateLimiter(window time.Duration, maxFails int) *authRateLimiter {
	return &authRateLimiter{
		attempts: make(map[string][]time.Time),
		window:   window,
		maxFails: maxFails,
	}
}

// record records a failed authentication attempt for the given IP.
func (rl *authRateLimiter) record(ip string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	rl.attempts[ip] = append(rl.attempts[ip], now)
	rl.cleanup(ip, now)
}

// allowed checks whether the IP is allowed to attempt authentication.
func (rl *authRateLimiter) allowed(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	rl.cleanup(ip, now)
	return len(rl.attempts[ip]) < rl.maxFails
}

// cleanup removes entries older than the window for the given IP.
func (rl *authRateLimiter) cleanup(ip string, now time.Time) {
	entries := rl.attempts[ip]
	cutoff := now.Add(-rl.window)
	i := 0
	for i < len(entries) && entries[i].Before(cutoff) {
		i++
	}
	if i > 0 {
		rl.attempts[ip] = entries[i:]
	}
	if len(rl.attempts[ip]) == 0 {
		delete(rl.attempts, ip)
	}
}

// extractIP extracts the remote IP from the request.
func extractIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// loginRateLimiter is the global rate limiter for authentication failures.
// 5 failed attempts within 5 minutes triggers a lockout.
var loginRateLimiter = newAuthRateLimiter(5*time.Minute, 5)
