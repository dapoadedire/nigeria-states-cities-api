package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetStatesHandler godoc
// @Summary Get all Nigerian states with cities
// @Description Get all states with nested cities, optionally filter by state name using query parameter
// @Tags states
// @Accept json
// @Produce json
// @Param name query string false "State name to filter by (case-insensitive)"
// @Success 200 {array} store.State "List of states with cities"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /states [get]
func (app *application) getStatesHandler(c *gin.Context) {
	stateName := c.Query("name")

	// If name query parameter is provided, filter by state
	if stateName != "" {
		states, err := app.store.States.GetByName(c.Request.Context(), stateName)
		if err != nil {
			app.logger.Errorw("failed to get state by name",
				"state", stateName,
				"error", err)
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Error:   "Internal server error",
				Message: "Failed to retrieve state data",
			})
			return
		}

		if len(states) == 0 {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "Not found",
				Message: "No state found with the name: " + stateName,
			})
			return
		}

		c.JSON(http.StatusOK, states)
		return
	}

	// Get all states with cities
	states, err := app.store.States.GetAll(c.Request.Context())
	if err != nil {
		app.logger.Errorw("failed to get all states", "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal server error",
			Message: "Failed to retrieve states data",
		})
		return
	}

	c.JSON(http.StatusOK, states)
}

// GetStateByIDHandler godoc
// @Summary Get a single state by ID
// @Description Get a specific state with its cities by state ID
// @Tags states
// @Accept json
// @Produce json
// @Param id path int true "State ID"
// @Success 200 {object} store.State "State with cities"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 404 {object} ErrorResponse "State not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /states/{id} [get]
func (app *application) getStateByIDHandler(c *gin.Context) {
	id, err := getIDParam(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Bad request",
			Message: "Invalid state ID",
		})
		return
	}

	state, err := app.store.States.GetByID(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "resource not found" {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "Not found",
				Message: "State not found",
			})
			return
		}
		app.logger.Errorw("failed to get state by ID", "id", id, "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal server error",
			Message: "Failed to retrieve state data",
		})
		return
	}

	c.JSON(http.StatusOK, state)
}

// GetStateCitiesHandler godoc
// @Summary Get cities for a specific state
// @Description Get all cities belonging to a specific state by state ID
// @Tags states
// @Accept json
// @Produce json
// @Param id path int true "State ID"
// @Success 200 {array} store.City "List of cities"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 404 {object} ErrorResponse "State not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /states/{id}/cities [get]
func (app *application) getStateCitiesHandler(c *gin.Context) {
	id, err := getIDParam(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Bad request",
			Message: "Invalid state ID",
		})
		return
	}

	// First check if state exists
	_, err = app.store.States.GetByID(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "resource not found" {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "Not found",
				Message: "State not found",
			})
			return
		}
		app.logger.Errorw("failed to get state", "id", id, "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal server error",
			Message: "Failed to retrieve state data",
		})
		return
	}

	cities, err := app.store.Cities.GetByStateID(c.Request.Context(), id)
	if err != nil {
		app.logger.Errorw("failed to get cities for state", "state_id", id, "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal server error",
			Message: "Failed to retrieve cities data",
		})
		return
	}

	c.JSON(http.StatusOK, cities)
}

// GetAllCitiesHandler godoc
// @Summary Get all cities
// @Description Get all cities in Nigeria
// @Tags cities
// @Accept json
// @Produce json
// @Success 200 {array} store.City "List of all cities"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /cities [get]
func (app *application) getAllCitiesHandler(c *gin.Context) {
	cities, err := app.store.Cities.GetAll(c.Request.Context())
	if err != nil {
		app.logger.Errorw("failed to get all cities", "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal server error",
			Message: "Failed to retrieve cities data",
		})
		return
	}

	c.JSON(http.StatusOK, cities)
}

// GetCityByIDHandler godoc
// @Summary Get a single city by ID
// @Description Get a specific city by city ID
// @Tags cities
// @Accept json
// @Produce json
// @Param id path int true "City ID"
// @Success 200 {object} store.City "City details"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 404 {object} ErrorResponse "City not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /cities/{id} [get]
func (app *application) getCityByIDHandler(c *gin.Context) {
	id, err := getIDParam(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Bad request",
			Message: "Invalid city ID",
		})
		return
	}

	city, err := app.store.Cities.GetByID(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "resource not found" {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "Not found",
				Message: "City not found",
			})
			return
		}
		app.logger.Errorw("failed to get city by ID", "id", id, "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "Internal server error",
			Message: "Failed to retrieve city data",
		})
		return
	}

	c.JSON(http.StatusOK, city)
}
