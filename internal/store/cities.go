package store

import (
	"context"
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// State represents a Nigerian state
type State struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	StateCode string  `json:"state_code"`   // e.g., "LA" for Lagos
	Latitude  string  `json:"latitude"`     // String to match API format
	Longitude string  `json:"longitude"`    // String to match API format
	Cities    []City  `json:"cities,omitempty"` // Nested cities
}

// City represents a city in Nigeria
type City struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	StateID   int64  `json:"state_id,omitempty"` // Omit in nested response
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
}

// StateStore handles database operations for states
type StateStore struct {
	db *sql.DB
}

// Expose db for health checks
func (s *StateStore) DB() *sql.DB {
	return s.db
}

// GetAll retrieves all states with their cities
func (s *StateStore) GetAll(ctx context.Context) ([]State, error) {
	query := `
		SELECT id, name, state_code, latitude, longitude
		FROM states
		ORDER BY name ASC
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var states []State
	for rows.Next() {
		var state State
		err := rows.Scan(
			&state.ID,
			&state.Name,
			&state.StateCode,
			&state.Latitude,
			&state.Longitude,
		)
		if err != nil {
			return nil, err
		}
		states = append(states, state)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	// Load cities for each state
	for i := range states {
		cities, err := s.getCitiesForState(ctx, states[i].ID)
		if err != nil {
			return nil, err
		}
		states[i].Cities = cities
	}

	return states, nil
}

// GetByID retrieves a single state by ID with its cities
func (s *StateStore) GetByID(ctx context.Context, id int64) (*State, error) {
	query := `
		SELECT id, name, state_code, latitude, longitude
		FROM states
		WHERE id = $1
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	var state State
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&state.ID,
		&state.Name,
		&state.StateCode,
		&state.Latitude,
		&state.Longitude,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}

	// Load cities for the state
	cities, err := s.getCitiesForState(ctx, state.ID)
	if err != nil {
		return nil, err
	}
	state.Cities = cities

	return &state, nil
}

// getCitiesForState is a helper to load cities for a state
func (s *StateStore) getCitiesForState(ctx context.Context, stateID int64) ([]City, error) {
	query := `
		SELECT id, name, latitude, longitude
		FROM cities
		WHERE state_id = $1
		ORDER BY name ASC
	`

	rows, err := s.db.QueryContext(ctx, query, stateID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cities []City
	for rows.Next() {
		var city City
		err := rows.Scan(
			&city.ID,
			&city.Name,
			&city.Latitude,
			&city.Longitude,
		)
		if err != nil {
			return nil, err
		}
		cities = append(cities, city)
	}

	return cities, rows.Err()
}

// GetByName retrieves states by name with cities (for ?state=Name filter)
func (s *StateStore) GetByName(ctx context.Context, name string) ([]State, error) {
	query := `
		SELECT id, name, state_code, latitude, longitude
		FROM states
		WHERE name ILIKE $1
		ORDER BY name ASC
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	rows, err := s.db.QueryContext(ctx, query, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var states []State
	for rows.Next() {
		var state State
		err := rows.Scan(
			&state.ID,
			&state.Name,
			&state.StateCode,
			&state.Latitude,
			&state.Longitude,
		)
		if err != nil {
			return nil, err
		}
		states = append(states, state)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	// Load cities for each state
	for i := range states {
		cities, err := s.getCitiesForState(ctx, states[i].ID)
		if err != nil {
			return nil, err
		}
		states[i].Cities = cities
	}

	return states, nil
}

// Create creates a new state
func (s *StateStore) Create(ctx context.Context, state *State) error {
	query := `
		INSERT INTO states (name, state_code, latitude, longitude)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	err := s.db.QueryRowContext(
		ctx,
		query,
		state.Name,
		state.StateCode,
		state.Latitude,
		state.Longitude,
	).Scan(&state.ID)

	return err
}

// CityStore handles database operations for cities
type CityStore struct {
	db *sql.DB
}

// GetAll retrieves all cities
func (c *CityStore) GetAll(ctx context.Context) ([]City, error) {
	query := `
		SELECT id, name, state_id, latitude, longitude
		FROM cities
		ORDER BY name ASC
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	rows, err := c.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cities []City
	for rows.Next() {
		var city City
		err := rows.Scan(
			&city.ID,
			&city.Name,
			&city.StateID,
			&city.Latitude,
			&city.Longitude,
		)
		if err != nil {
			return nil, err
		}
		cities = append(cities, city)
	}

	return cities, rows.Err()
}

// GetByID retrieves a single city by ID
func (c *CityStore) GetByID(ctx context.Context, id int64) (*City, error) {
	query := `
		SELECT id, name, state_id, latitude, longitude
		FROM cities
		WHERE id = $1
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	var city City
	err := c.db.QueryRowContext(ctx, query, id).Scan(
		&city.ID,
		&city.Name,
		&city.StateID,
		&city.Latitude,
		&city.Longitude,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &city, nil
}

// GetByStateID retrieves all cities for a specific state
func (c *CityStore) GetByStateID(ctx context.Context, stateID int64) ([]City, error) {
	query := `
		SELECT id, name, latitude, longitude
		FROM cities
		WHERE state_id = $1
		ORDER BY name ASC
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	rows, err := c.db.QueryContext(ctx, query, stateID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cities []City
	for rows.Next() {
		var city City
		err := rows.Scan(
			&city.ID,
			&city.Name,
			&city.Latitude,
			&city.Longitude,
		)
		if err != nil {
			return nil, err
		}
		cities = append(cities, city)
	}

	return cities, rows.Err()
}

// Create creates a new city
func (c *CityStore) Create(ctx context.Context, city *City) error {
	query := `
		INSERT INTO cities (name, state_id, latitude, longitude)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	err := c.db.QueryRowContext(
		ctx,
		query,
		city.Name,
		city.StateID,
		city.Latitude,
		city.Longitude,
	).Scan(&city.ID)

	return err
}
