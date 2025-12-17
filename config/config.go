package config

import (
	"log"
	"os"
	"strconv"
)

type Config struct {
	// Server config
	Port string

	// Database config
	DatabaseURL string

	// SMTP config
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	SMTPFrom     string

	// Worker config
	WorkerCount   int
	MaxRetries    int
	RetryDelay    int // seconds
	QueueSize     int
}

func Load() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "email_queue.db"),

		SMTPHost:     getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:     getEnvAsInt("SMTP_PORT", 587),
		SMTPUsername: getEnv("SMTP_USERNAME", ""),
		SMTPPassword: getEnv("SMTP_PASSWORD", ""),
		SMTPFrom:     getEnv("SMTP_FROM", ""),

		WorkerCount: getEnvAsInt("WORKER_COUNT", 3),
		MaxRetries:  getEnvAsInt("MAX_RETRIES", 3),
		RetryDelay:  getEnvAsInt("RETRY_DELAY", 5),
		QueueSize:   getEnvAsInt("QUEUE_SIZE", 100),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
		log.Printf("Warning: Invalid integer value for %s, using default %d", key, defaultValue)
	}
	return defaultValue
}
