package api

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

type LoginRequest struct {
	APIKey string `json:"api_key"`
}

type LoginResponse struct {
	Token     string `json:"token"`
	ExpiresIn int64  `json:"expires_in"`
}

// HandleLogin handles authentication requests
func (h *Handlers) HandleLogin(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    10005,
			"message": "Invalid request body",
		})
		return
	}

	// Simple API key validation (use environment variable)
	// IMPORTANT: Set API_KEY environment variable in production!
	// Example: export API_KEY=your-secure-api-key-here
	validAPIKey := os.Getenv("API_KEY")
	if validAPIKey == "" {
		validAPIKey = "your-secure-api-key-here-CHANGE-ME"
	}

	if req.APIKey != validAPIKey {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    10006,
			"message": "Invalid API key",
		})
		return
	}

	// Generate JWT token
	token, err := h.authMiddleware.GenerateToken("api-user")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    10007,
			"message": "Failed to generate token",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": LoginResponse{
			Token:     token,
			ExpiresIn: 86400, // 24 hours
		},
	})
}
