package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/vinniharu/panic-button-backend/internal/database"
	"github.com/vinniharu/panic-button-backend/internal/middleware"
	"github.com/vinniharu/panic-button-backend/internal/models"
	"github.com/vinniharu/panic-button-backend/internal/websocket"
)

// PanicHandler handles panic alert-related requests
type PanicHandler struct {
	db  *database.DB
	hub *websocket.Hub
}

// NewPanicHandler creates a new PanicHandler
func NewPanicHandler(db *database.DB, hub *websocket.Hub) *PanicHandler {
	return &PanicHandler{db: db, hub: hub}
}

// TriggerAlert handles panic alert triggering
func (h *PanicHandler) TriggerAlert(w http.ResponseWriter, r *http.Request) {
	var req models.TriggerAlertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.UserID == uuid.Nil {
		http.Error(w, "User ID is required", http.StatusBadRequest)
		return
	}

	// Validate location data
	locationErrors := middleware.ValidateLocation(
		req.Location.Latitude,
		req.Location.Longitude,
		req.Location.Accuracy,
	)
	if len(locationErrors) > 0 {
		middleware.SendValidationError(w, locationErrors)
		return
	}

	// Get user information
	user, err := h.db.GetUserByID(req.UserID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Create panic alert
	alert := &models.PanicAlert{
		ID:     uuid.New(),
		UserID: req.UserID,
	}

	if err := h.db.CreatePanicAlert(alert); err != nil {
		http.Error(w, "Failed to create panic alert", http.StatusInternalServerError)
		return
	}

	// Create initial location record
	location := &models.Location{
		ID:        uuid.New(),
		AlertID:   alert.ID,
		Latitude:  req.Location.Latitude,
		Longitude: req.Location.Longitude,
		Accuracy:  req.Location.Accuracy,
	}

	if err := h.db.CreateLocation(location); err != nil {
		http.Error(w, "Failed to record location", http.StatusInternalServerError)
		return
	}

	// Prepare response
	alert.User = user
	alert.LatestLocation = location

	// Broadcast to WebSocket clients
	h.hub.BroadcastNewAlert(*alert)

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(alert)
}

// UpdateLocation handles location updates for active alerts
func (h *PanicHandler) UpdateLocation(w http.ResponseWriter, r *http.Request) {
	var req models.UpdateLocationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.AlertID == uuid.Nil {
		http.Error(w, "Alert ID is required", http.StatusBadRequest)
		return
	}

	// Validate location data
	locationErrors := middleware.ValidateLocation(
		req.Location.Latitude,
		req.Location.Longitude,
		req.Location.Accuracy,
	)
	if len(locationErrors) > 0 {
		middleware.SendValidationError(w, locationErrors)
		return
	}

	// Create location record
	location := &models.Location{
		ID:        uuid.New(),
		AlertID:   req.AlertID,
		Latitude:  req.Location.Latitude,
		Longitude: req.Location.Longitude,
		Accuracy:  req.Location.Accuracy,
	}

	if err := h.db.CreateLocation(location); err != nil {
		http.Error(w, "Failed to record location", http.StatusInternalServerError)
		return
	}

	// Prepare location response for WebSocket broadcast
	locationResponse := models.LocationResponse{
		Latitude:  location.Latitude,
		Longitude: location.Longitude,
		Accuracy:  location.Accuracy,
		Timestamp: location.RecordedAt,
	}

	// Broadcast location update to WebSocket clients
	h.hub.BroadcastLocationUpdate(req.AlertID.String(), locationResponse)

	// Send response
	response := models.LocationUpdateResponse{
		Status: "updated",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetActiveAlerts retrieves all active panic alerts
func (h *PanicHandler) GetActiveAlerts(w http.ResponseWriter, r *http.Request) {
	alerts, err := h.db.GetActiveAlerts()
	if err != nil {
		http.Error(w, "Failed to retrieve active alerts", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(alerts)
}

// GetAlertHistory retrieves alert history with pagination
func (h *PanicHandler) GetAlertHistory(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	userID := r.URL.Query().Get("user_id")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	// Set defaults
	limit := 20
	offset := 0

	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	if offsetStr != "" {
		if parsedOffset, err := strconv.Atoi(offsetStr); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}

	// Get alert history
	alerts, total, err := h.db.GetAlertHistory(userID, limit, offset)
	if err != nil {
		http.Error(w, "Failed to retrieve alert history", http.StatusInternalServerError)
		return
	}

	response := models.AlertHistoryResponse{
		Total:  total,
		Alerts: alerts,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// AcknowledgeAlert acknowledges a panic alert
func (h *PanicHandler) AcknowledgeAlert(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	alertIDStr := vars["alert_id"]

	alertID, err := uuid.Parse(alertIDStr)
	if err != nil {
		http.Error(w, "Invalid alert ID", http.StatusBadRequest)
		return
	}

	response, err := h.db.AcknowledgeAlert(alertID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Broadcast acknowledgment to WebSocket clients
	h.hub.BroadcastAlertAcknowledged(alertID.String())

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// ResolveAlert resolves a panic alert
func (h *PanicHandler) ResolveAlert(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	alertIDStr := vars["alert_id"]

	alertID, err := uuid.Parse(alertIDStr)
	if err != nil {
		http.Error(w, "Invalid alert ID", http.StatusBadRequest)
		return
	}

	response, err := h.db.ResolveAlert(alertID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Broadcast resolution to WebSocket clients
	h.hub.BroadcastAlertResolved(alertID.String())

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
