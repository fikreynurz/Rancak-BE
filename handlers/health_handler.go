package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HealthHandler handles health-related endpoints
type HealthHandler struct{}

// NewHealthHandler creates a new health handler
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// TestConnection is a simple endpoint to check if the API is up and running
func (h *HealthHandler) TestConnection(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "API connection is working",
		"data": gin.H{
			"service": "Finance Manager API",
			"version": "1.0.0",
		},
	})
}
