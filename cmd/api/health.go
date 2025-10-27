package main

import (
	"net/http"
	"time"

	"github.com/dapoadedire/nigeria-states-cities-api/internal/store"
	"github.com/gin-gonic/gin"
)

// HealthCheckResponse represents the health check response
type HealthCheckResponse struct {
	Status      string `json:"status" example:"available"`
	Environment string `json:"environment" example:"production"`
	Timestamp   string `json:"timestamp" example:"2025-10-27T10:30:00Z"`
}

// HealthCheckHandler godoc
// @Summary Health check
// @Description Get the health status of the API
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} HealthCheckResponse "Health check response"
// @Failure 503 {object} ErrorResponse "Service unavailable"
// @Router /health [get]
func (app *application) healthCheckHandler(c *gin.Context) {
	// Check database connection
	stateStore, ok := app.store.States.(*store.StateStore)
	if !ok || stateStore.DB() == nil {
		c.JSON(http.StatusServiceUnavailable, ErrorResponse{
			Error:   "Service unavailable",
			Message: "Database connection is unavailable",
		})
		return
	}

	if err := stateStore.DB().Ping(); err != nil {
		app.logger.Errorw("database health check failed", "error", err)
		c.JSON(http.StatusServiceUnavailable, ErrorResponse{
			Error:   "Service unavailable",
			Message: "Database connection is unavailable",
		})
		return
	}

	c.JSON(http.StatusOK, HealthCheckResponse{
		Status:      "available",
		Environment: app.config.env,
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
	})
}
