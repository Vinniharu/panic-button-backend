package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/vinniharu/panic-button-backend/internal/database"
	"github.com/vinniharu/panic-button-backend/internal/handlers"
	"github.com/vinniharu/panic-button-backend/internal/middleware"
	"github.com/vinniharu/panic-button-backend/internal/websocket"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize database
	db, err := database.Initialize()
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	// Initialize WebSocket hub
	hub := websocket.NewHub()
	go hub.Run()

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(db)
	panicHandler := handlers.NewPanicHandler(db, hub)
	websocketHandler := handlers.NewWebSocketHandler(hub)

	// Setup router
	r := mux.NewRouter()

	// Security middleware (order matters)
	r.Use(middleware.SecurityMiddleware)
	r.Use(middleware.ContentSecurityPolicyMiddleware)
	r.Use(middleware.ValidateRequestSizeMiddleware(1024 * 1024)) // 1MB limit
	r.Use(middleware.SanitizeInputMiddleware)
	r.Use(middleware.RateLimitMiddleware(100, time.Minute)) // 100 requests per minute
	r.Use(middleware.ValidationMiddleware)
	r.Use(middleware.LoggingMiddleware)
	r.Use(middleware.CORSMiddleware)

	// Health check endpoint
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status":    "healthy",
			"timestamp": time.Now().Format(time.RFC3339),
		})
	})

	// API routes
	api := r.PathPrefix("/api").Subrouter()

	// Auth routes (no authentication required)
	auth := api.PathPrefix("/users").Subrouter()
	auth.HandleFunc("/register", authHandler.Register).Methods("POST")
	auth.HandleFunc("/login", authHandler.Login).Methods("POST")

	// Panic routes (authentication required)
	panic := api.PathPrefix("/panic").Subrouter()
	panic.Use(middleware.AuthMiddleware)
	panic.HandleFunc("/trigger", panicHandler.TriggerAlert).Methods("POST")
	panic.HandleFunc("/location", panicHandler.UpdateLocation).Methods("POST")
	panic.HandleFunc("/active", panicHandler.GetActiveAlerts).Methods("GET")
	panic.HandleFunc("/history", panicHandler.GetAlertHistory).Methods("GET")
	panic.HandleFunc("/{alert_id}/acknowledge", panicHandler.AcknowledgeAlert).Methods("POST")
	panic.HandleFunc("/{alert_id}/resolve", panicHandler.ResolveAlert).Methods("POST")

	// WebSocket endpoint
	r.HandleFunc("/ws/monitor", websocketHandler.HandleWebSocket)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
