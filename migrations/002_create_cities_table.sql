-- +goose Up
CREATE TABLE IF NOT EXISTS cities (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    state_id BIGINT NOT NULL,
    latitude VARCHAR(20),
    longitude VARCHAR(20),
    CONSTRAINT fk_state FOREIGN KEY (state_id) REFERENCES states(id) ON DELETE CASCADE
);

-- Create indexes for faster queries
CREATE INDEX idx_cities_name ON cities(name);
CREATE INDEX idx_cities_state_id ON cities(state_id);

-- Composite unique constraint to prevent duplicate city names in the same state
CREATE UNIQUE INDEX idx_cities_unique_name_state ON cities(name, state_id);

-- +goose Down
DROP INDEX IF EXISTS idx_cities_unique_name_state;
DROP INDEX IF EXISTS idx_cities_state_id;
DROP INDEX IF EXISTS idx_cities_name;
DROP TABLE IF EXISTS cities;
