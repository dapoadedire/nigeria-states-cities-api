package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// MetadataResponse represents API metadata
type MetadataResponse struct {
	TotalStates int    `json:"total_states" example:"37"`
	TotalCities int    `json:"total_cities" example:"800"`
	LastUpdated string `json:"last_updated" example:"2025-10-27"`
}

// GetMetadataHandler godoc
// @Summary Get API metadata
// @Description Get statistics about the API including total states and cities
// @Tags metadata
// @Accept json
// @Produce json
// @Success 200 {object} MetadataResponse "API metadata"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /metadata [get]
func (app *application) getMetadataHandler(c *gin.Context) {
	// Get all states to count them and their cities
	states, err := app.store.States.GetAll(c.Request.Context())
	if err != nil {
		app.logger.Errorw("failed to get states for metadata", "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal server error",
			Message: "Failed to retrieve metadata",
		})
		return
	}

	totalStates := len(states)
	totalCities := 0
	for _, state := range states {
		totalCities += len(state.Cities)
	}

	metadata := MetadataResponse{
		TotalStates: totalStates,
		TotalCities: totalCities,
		LastUpdated: "2025-10-27",
	}

	c.JSON(http.StatusOK, metadata)
}
