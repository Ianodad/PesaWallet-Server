package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all application configuration
type Config struct {
	// Server Configuration
	Port        string
	Environment string

	// Database Configuration
	DatabaseURI         string
	DatabaseMaxIdle     int
	DatabaseMaxOpen     int

	// JWT Configuration
	JWTSecret        string
	JWTExpiry        time.Duration
	JWTRefreshExpiry time.Duration

	// AI Provider Configuration
	GeminiAPIKey    string
	GeminiModel     string
	ClaudeAPIKey    string
	ClaudeModel     string
	CustomAIURL     string
	CustomAIEnabled bool

	// Supabase Configuration
	SupabaseURL        string
	SupabaseAnonKey    string
	SupabaseServiceKey string

	// Redis Configuration
	RedisURL      string
	RedisPassword string
	RedisDB       int

	// WebSocket Configuration
	WSPort           string
	WSMaxConnections int

	// Worker Configuration
	WorkerConcurrency int
	QueueName         string

	// CORS Configuration
	AllowedOrigins []string

	// Logging
	LogLevel  string
	LogFormat string
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	// Load .env file if it exists (ignore error in production)
	_ = godotenv.Load()

	cfg := &Config{
		Port:        getEnv("PORT", "3000"),
		Environment: getEnv("ENVIRONMENT", "development"),

		DatabaseURI:     getEnv("SUPABASE_DB_URI", ""),
		DatabaseMaxIdle: getEnvAsInt("DATABASE_MAX_IDLE_CONNS", 10),
		DatabaseMaxOpen: getEnvAsInt("DATABASE_MAX_OPEN_CONNS", 100),

		JWTSecret:        getEnv("JWT_SECRET", ""),
		JWTExpiry:        getEnvAsDuration("JWT_EXPIRY", "24h"),
		JWTRefreshExpiry: getEnvAsDuration("JWT_REFRESH_EXPIRY", "168h"),

		GeminiAPIKey:    getEnv("GEMINI_API_KEY", ""),
		GeminiModel:     getEnv("GEMINI_MODEL", "gemini-pro"),
		ClaudeAPIKey:    getEnv("CLAUDE_API_KEY", ""),
		ClaudeModel:     getEnv("CLAUDE_MODEL", "claude-3-sonnet-20240229"),
		CustomAIURL:     getEnv("CUSTOM_AI_GRPC_URL", "localhost:50051"),
		CustomAIEnabled: getEnvAsBool("CUSTOM_AI_ENABLED", false),

		SupabaseURL:        getEnv("SUPABASE_URL", ""),
		SupabaseAnonKey:    getEnv("SUPABASE_ANON_KEY", ""),
		SupabaseServiceKey: getEnv("SUPABASE_SERVICE_KEY", ""),

		RedisURL:      getEnv("REDIS_URL", "redis://localhost:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       getEnvAsInt("REDIS_DB", 0),

		WSPort:           getEnv("WS_PORT", "8080"),
		WSMaxConnections: getEnvAsInt("WS_MAX_CONNECTIONS", 10000),

		WorkerConcurrency: getEnvAsInt("WORKER_CONCURRENCY", 10),
		QueueName:         getEnv("QUEUE_NAME", "pesawallet-jobs"),

		AllowedOrigins: getEnvAsSlice("ALLOWED_ORIGINS", []string{"http://localhost:3000"}),

		LogLevel:  getEnv("LOG_LEVEL", "info"),
		LogFormat: getEnv("LOG_FORMAT", "json"),
	}

	// Validate required configuration
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Validate checks if all required configuration is present
func (c *Config) Validate() error {
	if c.DatabaseURI == "" {
		return fmt.Errorf("SUPABASE_DB_URI is required")
	}
	if c.JWTSecret == "" {
		return fmt.Errorf("JWT_SECRET is required")
	}
	return nil
}

// Helper functions to get environment variables

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	valueStr := getEnv(key, "")
	if value, err := strconv.ParseBool(valueStr); err == nil {
		return value
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue string) time.Duration {
	valueStr := getEnv(key, defaultValue)
	if value, err := time.ParseDuration(valueStr); err == nil {
		return value
	}
	duration, _ := time.ParseDuration(defaultValue)
	return duration
}

func getEnvAsSlice(key string, defaultValue []string) []string {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}
	// Simple comma-separated parsing
	var result []string
	for _, v := range splitByComma(valueStr) {
		if trimmed := trim(v); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func splitByComma(s string) []string {
	var result []string
	current := ""
	for _, char := range s {
		if char == ',' {
			result = append(result, current)
			current = ""
		} else {
			current += string(char)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}

func trim(s string) string {
	start := 0
	end := len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n') {
		end--
	}
	return s[start:end]
}
