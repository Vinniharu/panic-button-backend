package models

import (
	"time"

	"github.com/google/uuid"
)

// AlertStatus represents the possible states of a panic alert
type AlertStatus string

const (
	StatusActive       AlertStatus = "active"
	StatusAcknowledged AlertStatus = "acknowledged"
	StatusResolved     AlertStatus = "resolved"
)

// PanicAlert represents a panic alert in the system
type PanicAlert struct {
	ID             uuid.UUID   `json:"id" db:"id"`
	UserID         uuid.UUID   `json:"user_id" db:"user_id"`
	User           *User       `json:"user,omitempty"`
	Status         AlertStatus `json:"status" db:"status"`
	TriggeredAt    time.Time   `json:"triggered_at" db:"triggered_at"`
	AcknowledgedAt *time.Time  `json:"acknowledged_at,omitempty" db:"acknowledged_at"`
	ResolvedAt     *time.Time  `json:"resolved_at,omitempty" db:"resolved_at"`
	LatestLocation *Location   `json:"location,omitempty"`
}

// TriggerAlertRequest represents the request payload for triggering a panic alert
type TriggerAlertRequest struct {
	UserID   uuid.UUID       `json:"user_id" validate:"required"`
	Location LocationRequest `json:"location" validate:"required"`
}

// UpdateLocationRequest represents the request payload for updating location
type UpdateLocationRequest struct {
	AlertID  uuid.UUID       `json:"alert_id" validate:"required"`
	Location LocationRequest `json:"location" validate:"required"`
}

// AlertHistoryResponse represents the response for alert history
type AlertHistoryResponse struct {
	Total  int          `json:"total"`
	Alerts []PanicAlert `json:"alerts"`
}

// AlertHistoryRequest represents query parameters for alert history
type AlertHistoryRequest struct {
	UserID string `json:"user_id"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
}

// StatusUpdateResponse represents the response for status updates
type StatusUpdateResponse struct {
	ID             uuid.UUID  `json:"id"`
	Status         string     `json:"status"`
	AcknowledgedAt *time.Time `json:"acknowledged_at,omitempty"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
}

// LocationUpdateResponse represents the response for location updates
type LocationUpdateResponse struct {
	Status string `json:"status"`
}
