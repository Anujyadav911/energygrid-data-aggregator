package main

import (
	"os"
	"strconv"
	"time"
)

// Config holds application settings.
type Config struct {
	BaseURL           string
	AuthToken         string
	RateLimitInterval time.Duration
	BatchSize         int
	MaxRetries        int
}

// LoadConfig reads from env vars or falls back to defaults.
func LoadConfig() *Config {
	return &Config{
		BaseURL:           getEnv("API_BASE_URL", "http://localhost:3000"),
		AuthToken:         getEnv("API_AUTH_TOKEN", "interview_token_123"),
		RateLimitInterval: getDurationEnv("RATE_LIMIT_INTERVAL_MS", 1200) * time.Millisecond,
		BatchSize:         getIntEnv("BATCH_SIZE", 10),
		MaxRetries:        getIntEnv("MAX_RETRIES", 3),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func getIntEnv(key string, fallback int) int {
	if value, exists := os.LookupEnv(key); exists {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return fallback
}

func getDurationEnv(key string, fallbackMillis int) time.Duration {
	if value, exists := os.LookupEnv(key); exists {
		if i, err := strconv.Atoi(value); err == nil {
			return time.Duration(i)
		}
	}
	return time.Duration(fallbackMillis)
}
