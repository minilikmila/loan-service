package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

const (
	// DefaultServerPort is the default server port
	DefaultServerPort = "8080"
	// DefaultServerHost is the default server host
	DefaultServerHost = "localhost"
	// DefaultDBPort is the default database port
	DefaultDBPort = "5432"
	// DefaultDBHost is the default database host
	DefaultDBHost = "localhost"
	// DefaultDBUser is the default database user
	DefaultDBUser = "postgres"
	// DefaultDBPassword is the default database password
	DefaultDBPassword = "password"
	// DefaultDBName is the default database name
	DefaultDBName = "payrol_db"
	// DefaultDBSSLMode is the default database SSL mode
	DefaultDBSSLMode = "disable"
	// DefaultJWTSecret is the default JWT secret (should be changed in production)
	DefaultJWTSecret = "your-super-secret-jwt-key-change-in-production"
	// DefaultJWTExpiry is the default JWT expiry time
	DefaultJWTExpiry = 24 * time.Hour
	// DefaultRateLimitRequests is the default rate limit requests per window
	DefaultRateLimitRequests = 100
	// DefaultRateLimitWindow is the default rate limit window
	DefaultRateLimitWindow = time.Minute
	// DefaultLogLevel is the default log level
	DefaultLogLevel = "info"
	// DefaultLogFormat is the default log format
	DefaultLogFormat = "json"
)

// Config holds all configuration for the application
type Config struct {
	Server    ServerConfig
	Database  DatabaseConfig
	JWT       JWTConfig
	RateLimit RateLimitConfig
	Logging   LoggingConfig
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Port string
	Host string
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	Secret string
	Expiry time.Duration
}

// RateLimitConfig holds rate limiting configuration
type RateLimitConfig struct {
	Requests int
	Window   time.Duration
}

// LoggingConfig holds logging configuration
type LoggingConfig struct {
	Level  string
	Format string
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		// Don't fail if .env file doesn't exist
		_ = err
	}

	config := &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", DefaultServerPort),
			Host: getEnv("SERVER_HOST", DefaultServerHost),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", DefaultDBHost),
			Port:     getEnv("DB_PORT", DefaultDBPort),
			User:     getEnv("DB_USER", DefaultDBUser),
			Password: getEnv("DB_PASSWORD", DefaultDBPassword),
			Name:     getEnv("DB_NAME", DefaultDBName),
			SSLMode:  getEnv("DB_SSL_MODE", DefaultDBSSLMode),
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET", DefaultJWTSecret),
			Expiry: getEnvAsDuration("JWT_EXPIRY", DefaultJWTExpiry),
		},
		RateLimit: RateLimitConfig{
			Requests: getEnvAsInt("RATE_LIMIT_REQUESTS", DefaultRateLimitRequests),
			Window:   getEnvAsDuration("RATE_LIMIT_WINDOW", DefaultRateLimitWindow),
		},
		Logging: LoggingConfig{
			Level:  getEnv("LOG_LEVEL", DefaultLogLevel),
			Format: getEnv("LOG_FORMAT", DefaultLogFormat),
		},
	}

	// Validate configuration
	if err := config.validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return config, nil
}

// validate validates the configuration
func (c *Config) validate() error {
	if c.Server.Port == "" {
		return fmt.Errorf("server port cannot be empty")
	}

	if c.Database.Host == "" {
		return fmt.Errorf("database host cannot be empty")
	}

	if c.Database.Port == "" {
		return fmt.Errorf("database port cannot be empty")
	}

	if c.Database.User == "" {
		return fmt.Errorf("database user cannot be empty")
	}

	if c.Database.Name == "" {
		return fmt.Errorf("database name cannot be empty")
	}

	if c.JWT.Secret == "" {
		return fmt.Errorf("JWT secret cannot be empty")
	}

	if c.JWT.Expiry <= 0 {
		return fmt.Errorf("JWT expiry must be positive")
	}

	if c.RateLimit.Requests <= 0 {
		return fmt.Errorf("rate limit requests must be positive")
	}

	if c.RateLimit.Window <= 0 {
		return fmt.Errorf("rate limit window must be positive")
	}

	return nil
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt gets an environment variable as integer or returns a default value
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvAsDuration gets an environment variable as duration or returns a default value
func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
