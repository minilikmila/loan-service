package ports

import (
	"context"
	"loan-service/internal/domain/entities"
)

// AuthGRPCClient defines the interface for authentication service communication
type AuthGRPCClient interface {
	// ValidateToken validates a JWT token with the authentication service
	ValidateToken(ctx context.Context, token string) (*entities.User, error)

	// GetUserByID retrieves user information by ID from the authentication service
	GetUserByID(ctx context.Context, userID string) (*entities.User, error)

	// CreateUser creates a user in the authentication service (for signup sync)
	CreateUser(ctx context.Context, user *entities.User) error

	// UpdateUser updates user information in the authentication service
	UpdateUser(ctx context.Context, user *entities.User) error

	// DeleteUser deletes a user from the authentication service
	DeleteUser(ctx context.Context, userID string) error

	// HealthCheck checks the health of the authentication service
	HealthCheck(ctx context.Context) error

	// Close closes the gRPC connection
	Close() error
}

// ServiceRegistryClient defines the interface for service registry communication
type ServiceRegistryClient interface {
	// RegisterService registers this service with the service registry
	RegisterService(ctx context.Context, serviceInfo *ServiceInfo) error

	// UnregisterService unregisters this service from the service registry
	UnregisterService(ctx context.Context, serviceID string) error

	// GetService retrieves information about a specific service
	GetService(ctx context.Context, serviceName string) (*ServiceInfo, error)

	// ListServices lists all available services
	ListServices(ctx context.Context, filter string) ([]*ServiceInfo, error)

	// HealthCheck checks the health of the service registry
	HealthCheck(ctx context.Context) error

	// Close closes the gRPC connection
	Close() error
}

// ServiceInfo represents information about a service
type ServiceInfo struct {
	ServiceID     string            `json:"service_id"`
	ServiceName   string            `json:"service_name"`
	Version       string            `json:"version"`
	Host          string            `json:"host"`
	Port          int               `json:"port"`
	Protocol      string            `json:"protocol"`
	Endpoints     []string          `json:"endpoints"`
	Metadata      map[string]string `json:"metadata"`
	Status        string            `json:"status"`
	LastHeartbeat string            `json:"last_heartbeat"`
	RegisteredAt  string            `json:"registered_at"`
}

// GRPCClientManager manages multiple gRPC client connections
type GRPCClientManager interface {
	// GetAuthClient returns the authentication service client
	GetAuthClient() AuthGRPCClient

	// GetServiceRegistryClient returns the service registry client
	GetServiceRegistryClient() ServiceRegistryClient

	// RegisterService registers this service with the service registry
	RegisterService(ctx context.Context) error

	// UnregisterService unregisters this service from the service registry
	UnregisterService(ctx context.Context) error

	// HealthCheck checks the health of all connected services
	HealthCheck(ctx context.Context) map[string]error

	// GetHealthStatus returns the current health status
	GetHealthStatus() map[string]error

	// Close closes all gRPC connections
	Close() error
}
