package models

import (
	"time"

	"github.com/google/uuid"
)

// Location represents a location record in the system
type Location struct {
	ID         uuid.UUID `json:"id" db:"id"`
	AlertID    uuid.UUID `json:"alert_id" db:"alert_id"`
	Latitude   float64   `json:"latitude" db:"latitude"`
	Longitude  float64   `json:"longitude" db:"longitude"`
	Accuracy   *float64  `json:"accuracy,omitempty" db:"accuracy"`
	RecordedAt time.Time `json:"recorded_at" db:"recorded_at"`
}

// LocationRequest represents location data in requests
type LocationRequest struct {
	Latitude  float64   `json:"latitude" validate:"required,min=-90,max=90"`
	Longitude float64   `json:"longitude" validate:"required,min=-180,max=180"`
	Accuracy  *float64  `json:"accuracy,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// LocationResponse represents location data in responses
type LocationResponse struct {
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Accuracy  *float64  `json:"accuracy,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}
