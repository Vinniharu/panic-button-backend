package middleware

import (
	"net/http"
	"os"
	"strings"
)

// SecurityMiddleware adds security headers and HTTPS enforcement
func SecurityMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		environment := os.Getenv("ENVIRONMENT")
		
		// Enforce HTTPS in production
		if environment == "production" {
			if r.Header.Get("X-Forwarded-Proto") != "https" && r.TLS == nil {
				http.Redirect(w, r, "https://"+r.Host+r.RequestURI, http.StatusMovedPermanently)
				return
			}
		}

		// Add security headers
		w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		
		// Remove server header
		w.Header().Set("Server", "")

		next.ServeHTTP(w, r)
	})
}

// ContentSecurityPolicyMiddleware adds CSP headers
func ContentSecurityPolicyMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// CSP policy for API endpoints
		csp := "default-src 'none'; " +
			"connect-src 'self'; " +
			"frame-ancestors 'none'; " +
			"base-uri 'none'; " +
			"form-action 'none'"

		w.Header().Set("Content-Security-Policy", csp)

		next.ServeHTTP(w, r)
	})
}

// ValidateRequestSizeMiddleware limits request body size
func ValidateRequestSizeMiddleware(maxSize int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Limit request body size
			r.Body = http.MaxBytesReader(w, r.Body, maxSize)
			next.ServeHTTP(w, r)
		})
	}
}

// SanitizeInputMiddleware removes potentially dangerous characters
func SanitizeInputMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Sanitize query parameters
		for key, values := range r.URL.Query() {
			for i, value := range values {
				// Remove null bytes and control characters
				sanitized := strings.ReplaceAll(value, "\x00", "")
				sanitized = strings.ReplaceAll(sanitized, "\r", "")
				sanitized = strings.ReplaceAll(sanitized, "\n", "")
				r.URL.Query()[key][i] = sanitized
			}
		}

		next.ServeHTTP(w, r)
	})
}
