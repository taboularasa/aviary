package server

import (
	"net/http"
	"strings"
)

// defaultAllowedOrigins returns the default allowed origins based on the server's
// own address (localhost on the configured port).
func defaultAllowedOrigins(port int) []string {
	if port == 0 {
		port = 16677
	}
	return []string{
		"https://localhost",
		"http://localhost",
		"https://127.0.0.1",
		"http://127.0.0.1",
	}
}

// validateOrigin checks if the given origin is allowed by the configured origin list.
// Returns the validated origin string, or empty if not allowed.
func validateOrigin(r *http.Request, allowedOrigins []string) string {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return ""
	}
	for _, allowed := range allowedOrigins {
		if strings.EqualFold(origin, allowed) {
			return origin
		}
		// Allow origins with any port on the allowed host.
		if strings.HasPrefix(strings.ToLower(origin), strings.ToLower(allowed)+":") {
			return origin
		}
	}
	return ""
}

// setCORSHeaders sets proper CORS headers for a validated origin.
// Returns true if the origin was allowed.
func setCORSHeaders(w http.ResponseWriter, r *http.Request, allowedOrigins []string) bool {
	origin := validateOrigin(r, allowedOrigins)
	if origin == "" {
		return false
	}
	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Header().Set("Access-Control-Allow-Credentials", "true")
	w.Header().Set("Vary", "Origin")
	return true
}
