package database

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vinniharu/panic-button-backend/internal/models"
)

// User queries
const (
	createUserQuery = `
		INSERT INTO users (id, name, email, phone, password_hash, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, name, email, phone, created_at, updated_at`

	getUserByEmailQuery = `
		SELECT id, name, email, phone, password_hash, created_at, updated_at
		FROM users WHERE email = $1`

	getUserByIDQuery = `
		SELECT id, name, email, phone, created_at, updated_at
		FROM users WHERE id = $1`
)

// Alert queries
const (
	createPanicAlertQuery = `
		INSERT INTO panic_alerts (id, user_id, status, triggered_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, user_id, status, triggered_at, acknowledged_at, resolved_at`

	getActiveAlertsQuery = `
		SELECT a.id, a.user_id, a.status, a.triggered_at, a.acknowledged_at, a.resolved_at,
		       u.id, u.name, u.email, u.phone,
		       l.id, l.latitude, l.longitude, l.accuracy, l.recorded_at
		FROM panic_alerts a
		JOIN users u ON a.user_id = u.id
		LEFT JOIN (
			SELECT DISTINCT ON (alert_id) alert_id, id, latitude, longitude, accuracy, recorded_at
			FROM locations
			ORDER BY alert_id, recorded_at DESC
		) l ON a.id = l.alert_id
		WHERE a.status = 'active'
		ORDER BY a.triggered_at DESC`

	getAlertHistoryQuery = `
		SELECT a.id, a.user_id, a.status, a.triggered_at, a.acknowledged_at, a.resolved_at,
		       u.id, u.name, u.email, u.phone,
		       l.id, l.latitude, l.longitude, l.accuracy, l.recorded_at
		FROM panic_alerts a
		JOIN users u ON a.user_id = u.id
		LEFT JOIN (
			SELECT DISTINCT ON (alert_id) alert_id, id, latitude, longitude, accuracy, recorded_at
			FROM locations
			ORDER BY alert_id, recorded_at DESC
		) l ON a.id = l.alert_id
		WHERE ($1 = '' OR a.user_id = $1::uuid)
		ORDER BY a.triggered_at DESC
		LIMIT $2 OFFSET $3`

	countAlertHistoryQuery = `
		SELECT COUNT(*)
		FROM panic_alerts a
		WHERE ($1 = '' OR a.user_id = $1::uuid)`

	acknowledgeAlertQuery = `
		UPDATE panic_alerts
		SET status = 'acknowledged', acknowledged_at = $1
		WHERE id = $2 AND status = 'active'
		RETURNING id, status, acknowledged_at`

	resolveAlertQuery = `
		UPDATE panic_alerts
		SET status = 'resolved', resolved_at = $1
		WHERE id = $2 AND status IN ('active', 'acknowledged')
		RETURNING id, status, resolved_at`
)

// Location queries
const (
	createLocationQuery = `
		INSERT INTO locations (id, alert_id, latitude, longitude, accuracy, recorded_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, alert_id, latitude, longitude, accuracy, recorded_at`

	getLatestLocationQuery = `
		SELECT id, alert_id, latitude, longitude, accuracy, recorded_at
		FROM locations
		WHERE alert_id = $1
		ORDER BY recorded_at DESC
		LIMIT 1`
)

// CreateUser creates a new user in the database
func (db *DB) CreateUser(user *models.User) error {
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	row := db.QueryRow(createUserQuery,
		user.ID, user.Name, user.Email, user.Phone,
		user.PasswordHash, user.CreatedAt, user.UpdatedAt)

	return row.Scan(&user.ID, &user.Name, &user.Email, &user.Phone, &user.CreatedAt, &user.UpdatedAt)
}

// GetUserByEmail retrieves a user by email address
func (db *DB) GetUserByEmail(email string) (*models.User, error) {
	user := &models.User{}
	row := db.QueryRow(getUserByEmailQuery, email)

	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Phone,
		&user.PasswordHash, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}

	return user, nil
}

// GetUserByID retrieves a user by ID
func (db *DB) GetUserByID(id uuid.UUID) (*models.User, error) {
	user := &models.User{}
	row := db.QueryRow(getUserByIDQuery, id)

	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Phone,
		&user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}

	return user, nil
}

// CreatePanicAlert creates a new panic alert
func (db *DB) CreatePanicAlert(alert *models.PanicAlert) error {
	alert.TriggeredAt = time.Now()
	alert.Status = models.StatusActive

	row := db.QueryRow(createPanicAlertQuery,
		alert.ID, alert.UserID, alert.Status, alert.TriggeredAt)

	return row.Scan(&alert.ID, &alert.UserID, &alert.Status,
		&alert.TriggeredAt, &alert.AcknowledgedAt, &alert.ResolvedAt)
}

// GetActiveAlerts retrieves all active panic alerts
func (db *DB) GetActiveAlerts() ([]models.PanicAlert, error) {
	rows, err := db.Query(getActiveAlertsQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []models.PanicAlert
	for rows.Next() {
		alert := models.PanicAlert{}
		user := &models.User{}
		location := &models.Location{}

		err := rows.Scan(
			&alert.ID, &alert.UserID, &alert.Status, &alert.TriggeredAt,
			&alert.AcknowledgedAt, &alert.ResolvedAt,
			&user.ID, &user.Name, &user.Email, &user.Phone,
			&location.ID, &location.Latitude, &location.Longitude,
			&location.Accuracy, &location.RecordedAt,
		)
		if err != nil {
			return nil, err
		}

		alert.User = user
		if location.ID != uuid.Nil {
			alert.LatestLocation = location
		}
		alerts = append(alerts, alert)
	}

	return alerts, nil
}

// GetAlertHistory retrieves alert history with pagination
func (db *DB) GetAlertHistory(userID string, limit, offset int) ([]models.PanicAlert, int, error) {
	// Get total count
	var total int
	err := db.QueryRow(countAlertHistoryQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get alerts
	rows, err := db.Query(getAlertHistoryQuery, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var alerts []models.PanicAlert
	for rows.Next() {
		alert := models.PanicAlert{}
		user := &models.User{}
		location := &models.Location{}

		err := rows.Scan(
			&alert.ID, &alert.UserID, &alert.Status, &alert.TriggeredAt,
			&alert.AcknowledgedAt, &alert.ResolvedAt,
			&user.ID, &user.Name, &user.Email, &user.Phone,
			&location.ID, &location.Latitude, &location.Longitude,
			&location.Accuracy, &location.RecordedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		alert.User = user
		if location.ID != uuid.Nil {
			alert.LatestLocation = location
		}
		alerts = append(alerts, alert)
	}

	return alerts, total, nil
}

// AcknowledgeAlert acknowledges a panic alert
func (db *DB) AcknowledgeAlert(alertID uuid.UUID) (*models.StatusUpdateResponse, error) {
	now := time.Now()
	response := &models.StatusUpdateResponse{}

	row := db.QueryRow(acknowledgeAlertQuery, now, alertID)
	err := row.Scan(&response.ID, &response.Status, &response.AcknowledgedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("alert not found or already processed")
		}
		return nil, err
	}

	return response, nil
}

// ResolveAlert resolves a panic alert
func (db *DB) ResolveAlert(alertID uuid.UUID) (*models.StatusUpdateResponse, error) {
	now := time.Now()
	response := &models.StatusUpdateResponse{}

	row := db.QueryRow(resolveAlertQuery, now, alertID)
	err := row.Scan(&response.ID, &response.Status, &response.ResolvedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("alert not found or already resolved")
		}
		return nil, err
	}

	return response, nil
}

// CreateLocation creates a new location record
func (db *DB) CreateLocation(location *models.Location) error {
	location.RecordedAt = time.Now()

	row := db.QueryRow(createLocationQuery,
		location.ID, location.AlertID, location.Latitude,
		location.Longitude, location.Accuracy, location.RecordedAt)

	return row.Scan(&location.ID, &location.AlertID, &location.Latitude,
		&location.Longitude, &location.Accuracy, &location.RecordedAt)
}

// GetLatestLocation retrieves the latest location for an alert
func (db *DB) GetLatestLocation(alertID uuid.UUID) (*models.Location, error) {
	location := &models.Location{}
	row := db.QueryRow(getLatestLocationQuery, alertID)

	err := row.Scan(&location.ID, &location.AlertID, &location.Latitude,
		&location.Longitude, &location.Accuracy, &location.RecordedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no location found for alert")
		}
		return nil, err
	}

	return location, nil
}
