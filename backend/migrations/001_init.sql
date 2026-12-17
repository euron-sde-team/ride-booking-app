-- 001_init.sql  –  uber-clone schema
-- Run: psql -h localhost -U uber -d uber_clone -f backend/migrations/001_init.sql

BEGIN;

-- ===========================
-- Users (riders and drivers)
-- ===========================
CREATE TABLE IF NOT EXISTS users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    name          TEXT NOT NULL,
    role          TEXT NOT NULL CHECK (role IN ('rider','driver')),
    phone         TEXT,
    photo_url     TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ===========================
-- Drivers (extends users)
-- ===========================
CREATE TABLE IF NOT EXISTS drivers (
    user_id          UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    vehicle_model    TEXT NOT NULL,
    vehicle_color    TEXT NOT NULL,
    license_plate    TEXT NOT NULL UNIQUE,
    is_online        BOOLEAN NOT NULL DEFAULT FALSE,
    current_lat      DOUBLE PRECISION,
    current_lon      DOUBLE PRECISION,
    location_updated TIMESTAMPTZ,
    rating           NUMERIC(2,1) DEFAULT 5.0  -- average out of 5.0
);

-- ===========================
-- Rides
-- ===========================
CREATE TABLE IF NOT EXISTS rides (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rider_id        UUID NOT NULL REFERENCES users(id),
    driver_id       UUID REFERENCES users(id),
    pickup_lat      DOUBLE PRECISION NOT NULL,
    pickup_lon      DOUBLE PRECISION NOT NULL,
    pickup_address  TEXT NOT NULL,
    dropoff_lat     DOUBLE PRECISION NOT NULL,
    dropoff_lon     DOUBLE PRECISION NOT NULL,
    dropoff_address TEXT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'requested'
                        CHECK (status IN ('requested','accepted','arrived','ongoing','completed','cancelled')),
    fare_cents      INT NOT NULL,   -- estimated fare in cents
    distance_m      INT,            -- estimated distance in metres
    duration_s      INT,            -- estimated duration in seconds
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ===========================
-- Ride events (log)
-- ===========================
CREATE TABLE IF NOT EXISTS ride_events (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ride_id    UUID NOT NULL REFERENCES rides(id) ON DELETE CASCADE,
    event      TEXT NOT NULL,    -- e.g. 'requested', 'accepted', 'arrived', etc.
    lat        DOUBLE PRECISION,
    lon        DOUBLE PRECISION,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ===========================
-- Ratings
-- ===========================
CREATE TABLE IF NOT EXISTS ratings (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ride_id    UUID NOT NULL REFERENCES rides(id) ON DELETE CASCADE,
    rater_id   UUID NOT NULL REFERENCES users(id),
    ratee_id   UUID NOT NULL REFERENCES users(id),
    score      INT NOT NULL CHECK (score BETWEEN 1 AND 5),
    comment    TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(ride_id, rater_id, ratee_id)
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_users_email           ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_role            ON users(role);
CREATE INDEX IF NOT EXISTS idx_drivers_online        ON drivers(is_online) WHERE is_online = TRUE;
CREATE INDEX IF NOT EXISTS idx_rides_rider           ON rides(rider_id);
CREATE INDEX IF NOT EXISTS idx_rides_driver          ON rides(driver_id);
CREATE INDEX IF NOT EXISTS idx_rides_status          ON rides(status);
CREATE INDEX IF NOT EXISTS idx_ride_events_ride      ON ride_events(ride_id);
CREATE INDEX IF NOT EXISTS idx_ratings_ride          ON ratings(ride_id);
CREATE INDEX IF NOT EXISTS idx_ratings_ratee         ON ratings(ratee_id);

COMMIT;