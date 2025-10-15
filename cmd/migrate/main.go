package main

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"
	"github.com/lib/pq"
	"github.com/vinniharu/panic-button-backend/internal/database"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize database connection
	db, err := database.Initialize()
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	// Run migrations
	if err := runMigrations(db); err != nil {
		log.Fatal("Migration failed:", err)
	}

	fmt.Println("Database migrations completed successfully!")
}

func runMigrations(db *database.DB) error {
	// Create users table
	if err := createUsersTable(db); err != nil {
		return fmt.Errorf("failed to create users table: %w", err)
	}

	// Create panic_alerts table
	if err := createPanicAlertsTable(db); err != nil {
		return fmt.Errorf("failed to create panic_alerts table: %w", err)
	}

	// Create locations table
	if err := createLocationsTable(db); err != nil {
		return fmt.Errorf("failed to create locations table: %w", err)
	}

	return nil
}

func createUsersTable(db *database.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(255) NOT NULL,
		email VARCHAR(255) UNIQUE NOT NULL,
		phone VARCHAR(20) NOT NULL,
		password_hash VARCHAR(255) NOT NULL,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
	CREATE INDEX IF NOT EXISTS idx_users_phone ON users(phone);
	`

	_, err := db.Exec(query)
	if err != nil {
		// Check if it's a duplicate table error (PostgreSQL specific)
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "42P07" {
			fmt.Println("Users table already exists, skipping...")
			return nil
		}
		return err
	}

	fmt.Println("Users table created successfully")
	return nil
}

func createPanicAlertsTable(db *database.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS panic_alerts (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		status VARCHAR(20) NOT NULL DEFAULT 'active',
		triggered_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		acknowledged_at TIMESTAMP WITH TIME ZONE,
		resolved_at TIMESTAMP WITH TIME ZONE,
		CONSTRAINT valid_status CHECK (status IN ('active', 'acknowledged', 'resolved'))
	);

	CREATE INDEX IF NOT EXISTS idx_panic_alerts_user_id ON panic_alerts(user_id);
	CREATE INDEX IF NOT EXISTS idx_panic_alerts_status ON panic_alerts(status);
	CREATE INDEX IF NOT EXISTS idx_panic_alerts_triggered_at ON panic_alerts(triggered_at DESC);
	`

	_, err := db.Exec(query)
	if err != nil {
		// Check if it's a duplicate table error (PostgreSQL specific)
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "42P07" {
			fmt.Println("Panic alerts table already exists, skipping...")
			return nil
		}
		return err
	}

	fmt.Println("Panic alerts table created successfully")
	return nil
}

func createLocationsTable(db *database.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS locations (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		alert_id UUID NOT NULL REFERENCES panic_alerts(id) ON DELETE CASCADE,
		latitude DECIMAL(10, 8) NOT NULL,
		longitude DECIMAL(11, 8) NOT NULL,
		accuracy DECIMAL(10, 2),
		recorded_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_locations_alert_id ON locations(alert_id);
	CREATE INDEX IF NOT EXISTS idx_locations_recorded_at ON locations(recorded_at DESC);
	`

	_, err := db.Exec(query)
	if err != nil {
		// Check if it's a duplicate table error (PostgreSQL specific)
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "42P07" {
			fmt.Println("Locations table already exists, skipping...")
			return nil
		}
		return err
	}

	fmt.Println("Locations table created successfully")
	return nil
}
