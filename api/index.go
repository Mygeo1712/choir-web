package api

import (
	"choir-web/internal/shared"
	"net/http"

	"github.com/gin-gonic/gin"
)

// InitSupabase initializes the Supabase clients
// This should be called once at application startup
var supabaseClient, supabaseAuth = shared.InitSupabase()

// HealthHandler returns the API health status
func HealthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Choir Web API is running",
	})
}

// InitAPI initializes the API handlers
func InitAPI() {
	// Supabase clients are now initialized via shared.InitSupabase()
	// Use supabaseClient and supabaseAuth variables for database operations
	_ = supabaseClient
	_ = supabaseAuth
}
