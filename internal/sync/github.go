package sync

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/dapoadedire/nigeria-states-cities-api/internal/store"
)

const (
	// GitHub raw content URL for the states+cities JSON file
	DataSourceURL = "https://raw.githubusercontent.com/dr5hn/countries-states-cities-database/master/json/states%2Bcities.json"
	// Nigeria's country ID in the database
	NigeriaCountryID = 161
)

// StateData represents state information from GitHub
type StateData struct {
	ID        int        `json:"id"`
	Name      string     `json:"name"`
	StateCode string     `json:"state_code"`
	Latitude  string     `json:"latitude"`
	Longitude string     `json:"longitude"`
	CountryID int        `json:"country_id"`
	Cities    []CityData `json:"cities"`
}

// CityData represents city information from GitHub
type CityData struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
}

// DataSyncService handles fetching and syncing data from GitHub
type DataSyncService struct {
	store      store.Storage
	httpClient *http.Client
}

// NewDataSyncService creates a new data sync service
func NewDataSyncService(store store.Storage) *DataSyncService {
	return &DataSyncService{
		store:      store,
		httpClient: &http.Client{},
	}
}

// FetchDataFromGitHub fetches the states and cities data from GitHub
func (s *DataSyncService) FetchDataFromGitHub(ctx context.Context) ([]StateData, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, DataSourceURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var allStates []StateData
	if err := json.Unmarshal(body, &allStates); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return allStates, nil
}

// FilterNigeriaStates extracts only Nigerian states from all states
func (s *DataSyncService) FilterNigeriaStates(allStates []StateData) []StateData {
	var nigerianStates []StateData
	for _, state := range allStates {
		if state.CountryID == NigeriaCountryID {
			nigerianStates = append(nigerianStates, state)
		}
	}
	return nigerianStates
}

// SyncNigeriaData syncs Nigerian states and cities to the database
func (s *DataSyncService) SyncNigeriaData(ctx context.Context) (*SyncResult, error) {
	// Fetch all states data from GitHub
	allStates, err := s.FetchDataFromGitHub(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch data: %w", err)
	}

	// Filter only Nigerian states
	nigerianStates := s.FilterNigeriaStates(allStates)
	if len(nigerianStates) == 0 {
		return nil, fmt.Errorf("no Nigerian states found in data")
	}

	result := &SyncResult{
		StatesProcessed: 0,
		CitiesProcessed: 0,
		Errors:          []string{},
	}

	// Sync each state and its cities
	for _, stateData := range nigerianStates {
		// Create or update state
		state := &store.State{
			Name:      stateData.Name,
			StateCode: stateData.StateCode,
			Latitude:  stateData.Latitude,
			Longitude: stateData.Longitude,
		}

		if err := s.store.States.Create(ctx, state); err != nil {
			// If state already exists, skip or log error
			if !strings.Contains(err.Error(), "duplicate") && 
			   !strings.Contains(err.Error(), "unique constraint") {
				result.Errors = append(result.Errors, 
					fmt.Sprintf("Failed to create state %s: %v", stateData.Name, err))
			}
			// Try to get existing state ID for cities
			existingStates, err := s.store.States.GetByName(ctx, stateData.Name)
			if err == nil && len(existingStates) > 0 {
				state.ID = existingStates[0].ID
			}
		}

		if state.ID > 0 {
			result.StatesProcessed++

			// Sync cities for this state
			for _, cityData := range stateData.Cities {
				city := &store.City{
					Name:      cityData.Name,
					StateID:   state.ID,
					Latitude:  cityData.Latitude,
					Longitude: cityData.Longitude,
				}

				if err := s.store.Cities.Create(ctx, city); err != nil {
					// Skip duplicates silently
					if !strings.Contains(err.Error(), "duplicate") && 
					   !strings.Contains(err.Error(), "unique constraint") {
						result.Errors = append(result.Errors, 
							fmt.Sprintf("Failed to create city %s in %s: %v", 
								cityData.Name, stateData.Name, err))
					}
				} else {
					result.CitiesProcessed++
				}
			}
		}
	}

	return result, nil
}

// SyncResult represents the result of a sync operation
type SyncResult struct {
	StatesProcessed int      `json:"states_processed"`
	CitiesProcessed int      `json:"cities_processed"`
	Errors          []string `json:"errors,omitempty"`
}
