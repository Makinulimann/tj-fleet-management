package repository

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/makinulimann/transjakarta-fleet/internal/models"
)

// Database wraps the PostgreSQL connection pool
type Database struct {
	Pool *pgxpool.Pool
}

// Connect initializes and returns a connection pool to the database
func Connect(ctx context.Context, connStr string) (*Database, error) {
	config, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		return nil, fmt.Errorf("unable to parse database connection string: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("unable to establish connection pool: %w", err)
	}

	// Ensure connection is active
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	log.Println("Connected to PostgreSQL database successfully")
	return &Database{Pool: pool}, nil
}

// RunMigration executes the initial migration SQL to create tables
func (db *Database) RunMigration(ctx context.Context, migrationSQL string) error {
	_, err := db.Pool.Exec(ctx, migrationSQL)
	if err != nil {
		return fmt.Errorf("failed to run migration: %w", err)
	}
	log.Println("Database migration executed successfully")
	return nil
}

// SaveVehicleLocation persists a telemetry record to the vehicle_locations table
func (db *Database) SaveVehicleLocation(ctx context.Context, t models.Telemetry) error {
	query := `INSERT INTO vehicle_locations (vehicle_id, latitude, longitude, timestamp) VALUES ($1, $2, $3, $4)`
	_, err := db.Pool.Exec(ctx, query, t.VehicleID, t.Latitude, t.Longitude, t.Timestamp)
	if err != nil {
		return fmt.Errorf("failed to save vehicle location: %w", err)
	}
	return nil
}

// GetLatestLocation retrieves the most recent location for a given vehicle
func (db *Database) GetLatestLocation(ctx context.Context, vehicleID string) (*models.VehicleLocation, error) {
	query := `SELECT id, vehicle_id, latitude, longitude, timestamp FROM vehicle_locations WHERE vehicle_id = $1 ORDER BY timestamp DESC LIMIT 1`

	var loc models.VehicleLocation
	err := db.Pool.QueryRow(ctx, query, vehicleID).Scan(
		&loc.ID, &loc.VehicleID, &loc.Latitude, &loc.Longitude, &loc.Timestamp,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest location for vehicle %s: %w", vehicleID, err)
	}
	return &loc, nil
}

// GetLocationHistory retrieves location records for a vehicle within a time range (unix timestamps)
func (db *Database) GetLocationHistory(ctx context.Context, vehicleID string, start, end int64) ([]models.VehicleLocation, error) {
	query := `SELECT id, vehicle_id, latitude, longitude, timestamp FROM vehicle_locations WHERE vehicle_id = $1 AND timestamp >= $2 AND timestamp <= $3 ORDER BY timestamp ASC`

	rows, err := db.Pool.Query(ctx, query, vehicleID, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get location history for vehicle %s: %w", vehicleID, err)
	}
	defer rows.Close()

	var locations []models.VehicleLocation
	for rows.Next() {
		var loc models.VehicleLocation
		if err := rows.Scan(&loc.ID, &loc.VehicleID, &loc.Latitude, &loc.Longitude, &loc.Timestamp); err != nil {
			return nil, fmt.Errorf("failed to scan location row: %w", err)
		}
		locations = append(locations, loc)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating location rows: %w", err)
	}

	return locations, nil
}

// Close closes the database connection pool
func (db *Database) Close() {
	if db.Pool != nil {
		db.Pool.Close()
		log.Println("Database connection pool closed")
	}
}
