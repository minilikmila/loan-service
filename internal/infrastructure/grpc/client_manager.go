package grpc

import (
	"context"
	"fmt"
	"sync"
	"time"

	"loan-service/internal/domain/ports"
)

// GRPCClientManager manages multiple gRPC client connections
type GRPCClientManager struct {
	authClient            ports.AuthGRPCClient
	serviceRegistryClient ports.ServiceRegistryClient
	config                *ManagerConfig
	mu                    sync.RWMutex
	healthStatus          map[string]error
	lastHealthCheck       time.Time
}

// ManagerConfig holds configuration for the gRPC client manager
type ManagerConfig struct {
	AuthServiceConfig     *GRPCConfig
	ServiceRegistryConfig *GRPCConfig
	HealthCheckInterval   time.Duration
	ServiceRegistration   *ServiceRegistrationConfig
}

// ServiceRegistrationConfig holds configuration for service registration
type ServiceRegistrationConfig struct {
	ServiceName       string
	Version           string
	Host              string
	Port              int
	Protocol          string
	Endpoints         []string
	Metadata          map[string]string
	AutoRegister      bool
	HeartbeatInterval time.Duration
}

// DefaultManagerConfig returns default configuration for the gRPC client manager
func DefaultManagerConfig() *ManagerConfig {
	return &ManagerConfig{
		AuthServiceConfig:     AuthServiceConfig(),
		ServiceRegistryConfig: ServiceRegistryConfig(),
		HealthCheckInterval:   30 * time.Second,
		ServiceRegistration: &ServiceRegistrationConfig{
			ServiceName:       "loan-service",
			Version:           "1.0.0",
			Host:              "localhost",
			Port:              8080,
			Protocol:          "http",
			Endpoints:         []string{"/api/v1/health", "/api/v1/customers", "/api/v1/auth"},
			Metadata:          map[string]string{"type": "loan-processing", "environment": "development"},
			AutoRegister:      true,
			HeartbeatInterval: 60 * time.Second,
		},
	}
}

// NewGRPCClientManager creates a new gRPC client manager
func NewGRPCClientManager(config *ManagerConfig) (ports.GRPCClientManager, error) {
	manager := &GRPCClientManager{
		config:       config,
		healthStatus: make(map[string]error),
	}

	// Initialize authentication client
	authClient, err := NewAuthGRPCClient(config.AuthServiceConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create auth client: %w", err)
	}
	manager.authClient = authClient

	// Initialize service registry client
	serviceRegistryClient, err := NewServiceRegistryGRPCClient(config.ServiceRegistryConfig)
	if err != nil {
		// Log warning but don't fail - service registry is optional
		fmt.Printf("Warning: Failed to create service registry client: %v\n", err)
	} else {
		manager.serviceRegistryClient = serviceRegistryClient
	}

	// Start health check goroutine if auto-registration is enabled
	if config.ServiceRegistration.AutoRegister {
		go manager.startHealthCheckRoutine()
	}

	return manager, nil
}

// GetAuthClient returns the authentication service client
func (m *GRPCClientManager) GetAuthClient() ports.AuthGRPCClient {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.authClient
}

// GetServiceRegistryClient returns the service registry client
func (m *GRPCClientManager) GetServiceRegistryClient() ports.ServiceRegistryClient {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.serviceRegistryClient
}

// RegisterService registers this service with the service registry
func (m *GRPCClientManager) RegisterService(ctx context.Context) error {
	if m.serviceRegistryClient == nil {
		return fmt.Errorf("service registry client not available")
	}

	serviceInfo := &ports.ServiceInfo{
		ServiceID:     fmt.Sprintf("%s-%s", m.config.ServiceRegistration.ServiceName, m.config.ServiceRegistration.Version),
		ServiceName:   m.config.ServiceRegistration.ServiceName,
		Version:       m.config.ServiceRegistration.Version,
		Host:          m.config.ServiceRegistration.Host,
		Port:          m.config.ServiceRegistration.Port,
		Protocol:      m.config.ServiceRegistration.Protocol,
		Endpoints:     m.config.ServiceRegistration.Endpoints,
		Metadata:      m.config.ServiceRegistration.Metadata,
		Status:        "active",
		LastHeartbeat: time.Now().Format(time.RFC3339),
		RegisteredAt:  time.Now().Format(time.RFC3339),
	}

	return m.serviceRegistryClient.RegisterService(ctx, serviceInfo)
}

// UnregisterService unregisters this service from the service registry
func (m *GRPCClientManager) UnregisterService(ctx context.Context) error {
	if m.serviceRegistryClient == nil {
		return fmt.Errorf("service registry client not available")
	}

	serviceID := fmt.Sprintf("%s-%s", m.config.ServiceRegistration.ServiceName, m.config.ServiceRegistration.Version)
	return m.serviceRegistryClient.UnregisterService(ctx, serviceID)
}

// HealthCheck checks the health of all connected services
func (m *GRPCClientManager) HealthCheck(ctx context.Context) map[string]error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check auth service health
	if m.authClient != nil {
		if err := m.authClient.HealthCheck(ctx); err != nil {
			m.healthStatus["auth_service"] = err
		} else {
			m.healthStatus["auth_service"] = nil
		}
	}

	// Check service registry health
	if m.serviceRegistryClient != nil {
		if err := m.serviceRegistryClient.HealthCheck(ctx); err != nil {
			m.healthStatus["service_registry"] = err
		} else {
			m.healthStatus["service_registry"] = nil
		}
	}

	m.lastHealthCheck = time.Now()
	return m.healthStatus
}

// GetHealthStatus returns the current health status
func (m *GRPCClientManager) GetHealthStatus() map[string]error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	status := make(map[string]error)
	for k, v := range m.healthStatus {
		status[k] = v
	}
	return status
}

// Close closes all gRPC connections
func (m *GRPCClientManager) Close() error {
	var errors []error

	if m.authClient != nil {
		if err := m.authClient.Close(); err != nil {
			errors = append(errors, fmt.Errorf("failed to close auth client: %w", err))
		}
	}

	if m.serviceRegistryClient != nil {
		if err := m.serviceRegistryClient.Close(); err != nil {
			errors = append(errors, fmt.Errorf("failed to close service registry client: %w", err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("errors closing gRPC clients: %v", errors)
	}

	return nil
}

// startHealthCheckRoutine starts the health check routine
func (m *GRPCClientManager) startHealthCheckRoutine() {
	ticker := time.NewTicker(m.config.HealthCheckInterval)
	defer ticker.Stop()

	for range ticker.C {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		m.HealthCheck(ctx)
		cancel()
	}
}
