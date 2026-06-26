-- Migration: Create vehicle_locations table
CREATE TABLE IF NOT EXISTS vehicle_locations (
    id BIGSERIAL PRIMARY KEY,
    vehicle_id VARCHAR(50) NOT NULL,
    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,
    timestamp BIGINT NOT NULL
);

-- Index for fast lookups by vehicle_id ordered by timestamp descending
CREATE INDEX IF NOT EXISTS idx_vehicle_locations_id_ts ON vehicle_locations(vehicle_id, timestamp DESC);
