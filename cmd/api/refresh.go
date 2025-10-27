package main

import (
	"net/http"
	"time"

	"github.com/dapoadedire/nigeria-states-cities-api/internal/sync"
	"github.com/gin-gonic/gin"
)

// RefreshResponse represents the response from refresh endpoint
type RefreshResponse struct {
	Success         bool     `json:"success"`
	Message         string   `json:"message"`
	StatesProcessed int      `json:"states_processed"`
	CitiesProcessed int      `json:"cities_processed"`
	Duration        string   `json:"duration"`
	Errors          []string `json:"errors,omitempty"`
	Timestamp       string   `json:"timestamp"`
}

// RefreshDataHandler godoc
// @Summary Sync states and cities data from GitHub
// @Description Fetches the latest Nigerian states and cities data from the GitHub repository and updates the database
// @Tags admin
// @Accept json
// @Produce json
// @Success 200 {object} RefreshResponse "Data sync successful"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /admin/sync [post]
func (app *application) refreshDataHandler(c *gin.Context) {
	startTime := time.Now()

	app.logger.Info("Starting data refresh from GitHub")

	// Create sync service
	syncService := sync.NewDataSyncService(app.store)

	// Perform sync
	result, err := syncService.SyncNigeriaData(c.Request.Context())
	if err != nil {
		app.logger.Errorw("Failed to sync data", "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Sync failed",
			Message: err.Error(),
		})
		return
	}

	duration := time.Since(startTime)

	response := RefreshResponse{
		Success:         true,
		Message:         "Data refresh completed successfully",
		StatesProcessed: result.StatesProcessed,
		CitiesProcessed: result.CitiesProcessed,
		Duration:        duration.String(),
		Errors:          result.Errors,
		Timestamp:       time.Now().UTC().Format(time.RFC3339),
	}

	app.logger.Infow("Data refresh completed",
		"states", result.StatesProcessed,
		"cities", result.CitiesProcessed,
		"duration", duration.String(),
		"errors", len(result.Errors),
	)

	c.JSON(http.StatusOK, response)
}
