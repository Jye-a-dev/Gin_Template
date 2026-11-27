package utils

import (
	"time"

	"github.com/gin-gonic/gin"
)

// APIResponse defines the standard JSON envelope for successful API responses.
type APIResponse struct {
	Success   bool   `json:"success" example:"true"`
	Data      any    `json:"data,omitempty"`
	Message   string `json:"message" example:"Success"`
	Timestamp string `json:"timestamp" example:"2026-01-01T00:00:00Z"`
}

// ErrorResponse defines the standard JSON envelope for error API responses.
type ErrorResponse struct {
	Success   bool   `json:"success" example:"false"`
	Message   string `json:"message" example:"Validation failed"`
	Details   any    `json:"details,omitempty"`
	Timestamp string `json:"timestamp" example:"2026-01-01T00:00:00Z"`
}

// Success writes a standardized success JSON response.
func Success(c *gin.Context, statusCode int, data any, message string) {
	c.JSON(statusCode, APIResponse{
		Success:   true,
		Data:      data,
		Message:   message,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}

// Error writes a standardized error JSON response.
func Error(c *gin.Context, statusCode int, message string, details any) {
	c.JSON(statusCode, ErrorResponse{
		Success:   false,
		Message:   message,
		Details:   details,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}
