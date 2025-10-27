package main

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// ErrorResponse represents an error response structure
type ErrorResponse struct {
	Error   string `json:"error" example:"Bad request"`
	Message string `json:"message" example:"Invalid input provided"`
}

// ValidationError represents validation error details
type ValidationError struct {
	Error   string            `json:"error" example:"Validation failed"`
	Message string            `json:"message" example:"Invalid input data"`
	Fields  map[string]string `json:"fields,omitempty"`
}

// getIDParam extracts and parses the ID parameter from the URL
func getIDParam(c *gin.Context) (int64, error) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return 0, err
	}
	return id, nil
}

