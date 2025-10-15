package middleware

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
)

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationResponse represents the response for validation errors
type ValidationResponse struct {
	Error   string            `json:"error"`
	Details []ValidationError `json:"details,omitempty"`
}

// ValidateEmail validates email format
func ValidateEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

// ValidatePhone validates phone number format
func ValidatePhone(phone string) bool {
	// Remove spaces and special characters except +
	cleaned := regexp.MustCompile(`[^\d+]`).ReplaceAllString(phone, "")
	// Check if it starts with + and has 10-15 digits
	phoneRegex := regexp.MustCompile(`^\+[1-9]\d{9,14}$`)
	return phoneRegex.MatchString(cleaned)
}

// ValidatePassword validates password strength
func ValidatePassword(password string) []string {
	var errors []string
	
	if len(password) < 8 {
		errors = append(errors, "Password must be at least 8 characters long")
	}
	
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasDigit := regexp.MustCompile(`\d`).MatchString(password)
	hasSpecial := regexp.MustCompile(`[!@#$%^&*(),.?":{}|<>]`).MatchString(password)
	
	if !hasUpper {
		errors = append(errors, "Password must contain at least one uppercase letter")
	}
	if !hasLower {
		errors = append(errors, "Password must contain at least one lowercase letter")
	}
	if !hasDigit {
		errors = append(errors, "Password must contain at least one digit")
	}
	if !hasSpecial {
		errors = append(errors, "Password must contain at least one special character")
	}
	
	return errors
}

// ValidateCoordinates validates latitude and longitude
func ValidateCoordinates(lat, lng float64) []string {
	var errors []string
	
	if lat < -90 || lat > 90 {
		errors = append(errors, "Latitude must be between -90 and 90")
	}
	
	if lng < -180 || lng > 180 {
		errors = append(errors, "Longitude must be between -180 and 180")
	}
	
	return errors
}

// ValidateUserRegistration validates user registration data
func ValidateUserRegistration(name, email, phone, password string) []ValidationError {
	var errors []ValidationError
	
	if strings.TrimSpace(name) == "" {
		errors = append(errors, ValidationError{Field: "name", Message: "Name is required"})
	} else if len(name) < 2 || len(name) > 255 {
		errors = append(errors, ValidationError{Field: "name", Message: "Name must be between 2 and 255 characters"})
	}
	
	if strings.TrimSpace(email) == "" {
		errors = append(errors, ValidationError{Field: "email", Message: "Email is required"})
	} else if !ValidateEmail(email) {
		errors = append(errors, ValidationError{Field: "email", Message: "Invalid email format"})
	}
	
	if strings.TrimSpace(phone) == "" {
		errors = append(errors, ValidationError{Field: "phone", Message: "Phone number is required"})
	} else if !ValidatePhone(phone) {
		errors = append(errors, ValidationError{Field: "phone", Message: "Invalid phone number format"})
	}
	
	if strings.TrimSpace(password) == "" {
		errors = append(errors, ValidationError{Field: "password", Message: "Password is required"})
	} else {
		passwordErrors := ValidatePassword(password)
		for _, err := range passwordErrors {
			errors = append(errors, ValidationError{Field: "password", Message: err})
		}
	}
	
	return errors
}

// ValidateLocation validates location data
func ValidateLocation(lat, lng float64, accuracy *float64) []ValidationError {
	var errors []ValidationError
	
	coordErrors := ValidateCoordinates(lat, lng)
	for _, err := range coordErrors {
		if strings.Contains(err, "Latitude") {
			errors = append(errors, ValidationError{Field: "latitude", Message: err})
		} else {
			errors = append(errors, ValidationError{Field: "longitude", Message: err})
		}
	}
	
	if accuracy != nil && (*accuracy < 0 || *accuracy > 100) {
		errors = append(errors, ValidationError{Field: "accuracy", Message: "Accuracy must be between 0 and 100 meters"})
	}
	
	return errors
}

// ValidationMiddleware provides input validation
func ValidationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only validate POST and PUT requests with JSON bodies
		if r.Method == "POST" || r.Method == "PUT" {
			if r.Header.Get("Content-Type") != "application/json" {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				response := ValidationResponse{
					Error: "Content-Type must be application/json",
				}
				json.NewEncoder(w).Encode(response)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

// SendValidationError sends a validation error response
func SendValidationError(w http.ResponseWriter, errors []ValidationError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	
	response := ValidationResponse{
		Error:   "Validation failed",
		Details: errors,
	}
	
	json.NewEncoder(w).Encode(response)
}
