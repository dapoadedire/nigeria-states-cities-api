-- +goose Up
CREATE TABLE IF NOT EXISTS states (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    state_code VARCHAR(10) NOT NULL UNIQUE,
    latitude VARCHAR(20),
    longitude VARCHAR(20)
);

-- Create index for faster searches
CREATE INDEX idx_states_name ON states(name);
CREATE INDEX idx_states_code ON states(state_code);

-- +goose Down
DROP INDEX IF EXISTS idx_states_code;
DROP INDEX IF EXISTS idx_states_name;
DROP TABLE IF EXISTS states;
