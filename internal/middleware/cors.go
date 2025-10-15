package middleware

import (
	"net/http"
	"os"
	"strings"
)

// CORSMiddleware handles Cross-Origin Resource Sharing with React Native support
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get allowed origins from environment
		allowedOrigins := os.Getenv("ALLOWED_ORIGINS")
		environment := os.Getenv("ENVIRONMENT")
		origin := r.Header.Get("Origin")

		// Default allowed origins for development (includes React Native)
		defaultOrigins := []string{
			"http://localhost:3000", // React web development
			"http://localhost:3001", // Alternative React port
			"http://localhost:8080", // Alternative dev port
			"http://127.0.0.1:3000", // Localhost alternative
			"http://127.0.0.1:3001", // Localhost alternative
			"capacitor://localhost", // Capacitor apps
			"ionic://localhost",     // Ionic apps
			"file://",               // File protocol for mobile apps
		}

		// Parse allowed origins from environment
		var origins []string
		if allowedOrigins != "" {
			origins = strings.Split(allowedOrigins, ",")
			// Trim whitespace from each origin
			for i, origin := range origins {
				origins[i] = strings.TrimSpace(origin)
			}
		} else {
			origins = defaultOrigins
		}

		// Check if origin is allowed or if it's a mobile app request
		allowed := false
		isReactNative := false
		isMobileApp := false

		// Check for React Native and mobile app indicators
		userAgent := r.Header.Get("User-Agent")
		if userAgent != "" {
			isReactNative = strings.Contains(userAgent, "ReactNative") ||
				strings.Contains(userAgent, "Expo") ||
				strings.Contains(userAgent, "react-native")
			isMobileApp = strings.Contains(userAgent, "okhttp") || // Android
				strings.Contains(userAgent, "CFNetwork") || // iOS
				strings.Contains(userAgent, "Mobile")
		}

		// Check if origin is null/undefined (common in React Native)
		originEmpty := origin == "" || origin == "null" || origin == "undefined"

		// Allow requests from:
		// 1. Explicitly allowed origins
		// 2. React Native apps (origin is empty/null)
		// 3. Mobile apps (detected by user agent)
		// 4. Development environment with empty origin
		for _, allowedOrigin := range origins {
			if allowedOrigin == origin {
				allowed = true
				break
			}
		}

		// Allow React Native and mobile app requests
		if !allowed && (isReactNative || isMobileApp || (environment == "development" && originEmpty)) {
			allowed = true
		}

		// Set CORS headers
		if allowed {
			if origin != "" && origin != "null" && origin != "undefined" {
				w.Header().Set("Access-Control-Allow-Origin", origin)
			} else {
				// For React Native and mobile apps, use the first allowed origin or *
				if len(origins) > 0 && origins[0] != "*" {
					w.Header().Set("Access-Control-Allow-Origin", origins[0])
				} else {
					w.Header().Set("Access-Control-Allow-Origin", "*")
				}
			}
		} else if r.Method == "OPTIONS" {
			// Allow preflight requests for debugging
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}

		// Enhanced headers for React Native support
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
		w.Header().Set("Access-Control-Allow-Headers",
			"Content-Type, Authorization, X-Requested-With, Accept, Origin, Cache-Control, Pragma, Date")

		// Only set credentials for web origins (not for React Native)
		if !isReactNative && !isMobileApp && origin != "" && origin != "null" && origin != "undefined" {
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}

		w.Header().Set("Access-Control-Max-Age", "86400")

		// Add security headers
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")

		// Handle preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
