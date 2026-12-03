package utils

import (
	"time"

	"github.com/gin-gonic/gin"
)

// APIResponse defines the standard JSON envelope returned by all REST endpoints.
type APIResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message,omitempty"`
	Data      any    `json:"data,omitempty"`
	Error     string `json:"error,omitempty"`
	Timestamp string `json:"timestamp"`
}

// RespondSuccess sends a standardized success JSON payload.
func RespondSuccess(c *gin.Context, statusCode int, message string, data any) {
	c.JSON(statusCode, APIResponse{
		Success:   true,
		Message:   message,
		Data:      data,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}

// RespondError sends a standardized error JSON payload.
func RespondError(c *gin.Context, statusCode int, message string, errDetail string) {
	c.JSON(statusCode, APIResponse{
		Success:   false,
		Message:   message,
		Error:     errDetail,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}
