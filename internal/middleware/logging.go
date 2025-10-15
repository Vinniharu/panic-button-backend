package middleware

import (
	"log"
	"net/http"
	"time"
)

// LoggingMiddleware logs HTTP requests with enhanced information
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		// Wrap the response writer to capture status code
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		
		// Process the request
		next.ServeHTTP(wrapped, r)
		
		// Calculate duration
		duration := time.Since(start)
		
		// Get client IP (considering proxies)
		clientIP := r.RemoteAddr
		if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
			clientIP = forwarded
		} else if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
			clientIP = realIP
		}
		
		// Get user ID from headers (set by auth middleware)
		userID := r.Header.Get("X-User-ID")
		
		// Log the request with enhanced information
		log.Printf("[%s] %s %s %d %v IP:%s UserID:%s UserAgent:%s",
			start.Format("2006-01-02 15:04:05"),
			r.Method,
			r.URL.Path,
			wrapped.statusCode,
			duration,
			clientIP,
			userID,
			r.UserAgent(),
		)
		
		// Log errors with more detail
		if wrapped.statusCode >= 400 {
			log.Printf("ERROR: %s %s failed with status %d for IP %s",
				r.Method,
				r.URL.Path,
				wrapped.statusCode,
				clientIP,
			)
		}
	})
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
