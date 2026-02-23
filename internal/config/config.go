package config

import (
	"os"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all application configuration
type Config struct {
	// App
	AppURL      string
	Environment string
	Port        string

	// Supabase
	SupabaseURL        string
	SupabaseAnonKey    string
	SupabaseServiceKey string

	// JWT
	JWTSecret string

	// Resend
	ResendAPIKey string
}

// Load loads configuration from environment variables
func Load() *Config {
	// Load .env file if exists (for local development)
	_ = godotenv.Load()

	return &Config{
		AppURL:             getEnv("APP_URL", "http://localhost:8080"),
		Environment:        getEnv("ENVIRONMENT", "development"),
		Port:               getEnv("PORT", "8080"),
		SupabaseURL:        getEnv("SUPABASE_URL", ""),
		SupabaseAnonKey:    getEnv("SUPABASE_ANON_KEY", ""),
		SupabaseServiceKey: getEnv("SUPABASE_SERVICE_KEY", ""),
		JWTSecret:          getEnv("JWT_SECRET", "default-secret-change-in-production"),
		ResendAPIKey:       getEnv("RESEND_API_KEY", ""),
	}
}

// getEnv gets environment variable or returns default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// TokenExpiry returns default token expiry time
func (c *Config) TokenExpiry() time.Duration {
	return 24 * time.Hour * 7 // 7 days
}
