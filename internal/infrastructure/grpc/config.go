package grpc

import (
	"os"
	"strconv"
	"time"
)

// GRPCConfig holds configuration for gRPC connections
type GRPCConfig struct {
	Host           string        `json:"host"`
	Port           int           `json:"port"`
	DialTimeout    time.Duration `json:"dial_timeout"`
	RequestTimeout time.Duration `json:"request_timeout"`
	MaxRetries     int           `json:"max_retries"`
	RetryDelay     time.Duration `json:"retry_delay"`
}

// DefaultGRPCConfig returns default gRPC configuration
func DefaultGRPCConfig() *GRPCConfig {
	return &GRPCConfig{
		Host:           "localhost",
		Port:           50051,
		DialTimeout:    10 * time.Second,
		RequestTimeout: 30 * time.Second,
		MaxRetries:     3,
		RetryDelay:     1 * time.Second,
	}
}

// AuthServiceConfig returns configuration for authentication service
func AuthServiceConfig() *GRPCConfig {
	config := DefaultGRPCConfig()
	config.Host = "localhost"
	config.Port = 50051
	return config
}

// ServiceRegistryConfig returns configuration for service registry
func ServiceRegistryConfig() *GRPCConfig {
	config := DefaultGRPCConfig()
	config.Host = "localhost"
	config.Port = 50052
	return config
}

// LoadGRPCConfig loads gRPC configuration from environment variables
func LoadGRPCConfig(serviceName string) *GRPCConfig {
	config := DefaultGRPCConfig()

	// Override with environment variables if available
	if host := getEnv("GRPC_"+serviceName+"_HOST", ""); host != "" {
		config.Host = host
	}

	if port := getEnvAsInt("GRPC_"+serviceName+"_PORT", 0); port > 0 {
		config.Port = port
	}

	if dialTimeout := getEnvAsDuration("GRPC_"+serviceName+"_DIAL_TIMEOUT", 0); dialTimeout > 0 {
		config.DialTimeout = dialTimeout
	}

	if requestTimeout := getEnvAsDuration("GRPC_"+serviceName+"_REQUEST_TIMEOUT", 0); requestTimeout > 0 {
		config.RequestTimeout = requestTimeout
	}

	if maxRetries := getEnvAsInt("GRPC_"+serviceName+"_MAX_RETRIES", 0); maxRetries > 0 {
		config.MaxRetries = maxRetries
	}

	if retryDelay := getEnvAsDuration("GRPC_"+serviceName+"_RETRY_DELAY", 0); retryDelay > 0 {
		config.RetryDelay = retryDelay
	}

	return config
}

// Helper functions for environment variable loading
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
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
