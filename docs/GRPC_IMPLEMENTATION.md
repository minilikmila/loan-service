# gRPC Implementation Guide

## Overview

This document describes the gRPC implementation for the Salary Advance Loan Service, which enables communication with external services including authentication and service registry.

## Architecture

### Service Communication Pattern

```
┌─────────────────┐    gRPC    ┌──────────────────┐
│   Loan Service  │ ────────── │ Authentication   │
│                 │            │ Service          │
└─────────────────┘            └──────────────────┘
         │
         │ gRPC
         ▼
┌─────────────────┐
│ Service Registry│
└─────────────────┘
```

### Key Components

1. **gRPC Clients**: Handle communication with external services
2. **Client Manager**: Manages multiple gRPC connections
3. **Authentication Middleware**: Uses external auth service for token validation
4. **Sync Service**: Handles user synchronization between services
5. **Service Registry**: Manages service discovery and health monitoring

## Protobuf Definitions

### Authentication Service (`proto/auth.proto`)

```protobuf
service AuthService {
  rpc ValidateToken(ValidateTokenRequest) returns (ValidateTokenResponse);
  rpc GetUserByID(GetUserByIDRequest) returns (GetUserByIDResponse);
  rpc CreateUser(CreateUserRequest) returns (CreateUserResponse);
  rpc UpdateUser(UpdateUserRequest) returns (UpdateUserResponse);
  rpc DeleteUser(DeleteUserRequest) returns (DeleteUserResponse);
  rpc HealthCheck(HealthCheckRequest) returns (HealthCheckResponse);
}
```

### Service Registry (`proto/service_registry.proto`)

```protobuf
service ServiceRegistry {
  rpc RegisterService(RegisterServiceRequest) returns (RegisterServiceResponse);
  rpc UnregisterService(UnregisterServiceRequest) returns (UnregisterServiceResponse);
  rpc GetService(GetServiceRequest) returns (GetServiceResponse);
  rpc ListServices(ListServicesRequest) returns (ListServicesResponse);
  rpc HealthCheck(HealthCheckRequest) returns (HealthCheckResponse);
}
```

### Common Types (`proto/common.proto`)

```protobuf
service CommonService {
  rpc HealthCheck(HealthCheckRequest) returns (HealthCheckResponse);
  rpc GetServiceInfo(GetServiceInfoRequest) returns (GetServiceInfoResponse);
}
```

## Configuration

### Environment Variables

```bash
# Authentication Service
GRPC_AUTH_HOST=localhost
GRPC_AUTH_PORT=50051
GRPC_AUTH_DIAL_TIMEOUT=10s
GRPC_AUTH_REQUEST_TIMEOUT=30s

# Service Registry
GRPC_SERVICE_REGISTRY_HOST=localhost
GRPC_SERVICE_REGISTRY_PORT=50052
GRPC_SERVICE_REGISTRY_DIAL_TIMEOUT=10s
GRPC_SERVICE_REGISTRY_REQUEST_TIMEOUT=30s

# Service Registration
GRPC_SERVICE_NAME=loan-service
GRPC_SERVICE_VERSION=1.0.0
GRPC_SERVICE_HOST=localhost
GRPC_SERVICE_PORT=8080
```

### Default Configuration

```go
func DefaultManagerConfig() *ManagerConfig {
    return &ManagerConfig{
        AuthServiceConfig: &GRPCConfig{
            Host:            "localhost",
            Port:            50051,
            DialTimeout:     10 * time.Second,
            RequestTimeout:  30 * time.Second,
            MaxRetries:      3,
            RetryDelay:      1 * time.Second,
        },
        ServiceRegistryConfig: &GRPCConfig{
            Host:            "localhost",
            Port:            50052,
            DialTimeout:     10 * time.Second,
            RequestTimeout:  30 * time.Second,
            MaxRetries:      3,
            RetryDelay:      1 * time.Second,
        },
        HealthCheckInterval: 30 * time.Second,
        ServiceRegistration: &ServiceRegistrationConfig{
            ServiceName:      "loan-service",
            Version:          "1.0.0",
            Host:             "localhost",
            Port:             8080,
            Protocol:         "http",
            Endpoints:        []string{"/api/v1/health", "/api/v1/customers", "/api/v1/auth"},
            Metadata:         map[string]string{"type": "loan-processing", "environment": "development"},
            AutoRegister:     true,
            HeartbeatInterval: 60 * time.Second,
        },
    }
}
```

## Usage Examples

### 1. Initialize gRPC Client Manager

```go
import (
    "loan-service/internal/infrastructure/grpc"
    "loan-service/internal/domain/ports"
)

func main() {
    // Create gRPC client manager
    grpcConfig := grpc.DefaultManagerConfig()
    grpcManager, err := grpc.NewGRPCClientManager(grpcConfig)
    if err != nil {
        log.Fatalf("Failed to create gRPC manager: %v", err)
    }
    defer grpcManager.Close()

    // Register service with service registry
    if err := grpcManager.RegisterService(context.Background()); err != nil {
        log.Printf("Warning: Failed to register service: %v", err)
    }
}
```

### 2. Use Authentication Client

```go
// Get authentication client
authClient := grpcManager.GetAuthClient()

// Validate token
user, err := authClient.ValidateToken(ctx, token)
if err != nil {
    return fmt.Errorf("token validation failed: %w", err)
}

// Create user in auth service
err = authClient.CreateUser(ctx, user)
if err != nil {
    return fmt.Errorf("failed to create user: %w", err)
}
```

### 3. Use Authentication Middleware

```go
import (
    "loan-service/internal/glue/middleware"
)

func setupRoutes(router *gin.Engine, grpcManager ports.GRPCClientManager) {
    // Create gRPC authentication middleware
    grpcAuthMiddleware := middleware.NewGRPCAuthMiddleware(
        grpcManager.GetAuthClient(),
        30*time.Second,
    )

    // Protected routes
    protected := router.Group("/api/v1")
    protected.Use(grpcAuthMiddleware.AuthRequired())

    // Role-based routes
    adminRoutes := protected.Group("/admin")
    adminRoutes.Use(grpcAuthMiddleware.RoleRequired([]string{"admin"}))
    {
        adminRoutes.POST("/users", createUserHandler)
    }
}
```

### 4. User Synchronization

```go
import (
    "loan-service/internal/application/services"
)

func setupServices(grpcManager ports.GRPCClientManager, userRepo ports.UserRepository) {
    // Create sync service
    syncService := services.NewSyncService(
        grpcManager.GetAuthClient(),
        userRepo,
        grpcManager,
    )

    // Handle user signup with synchronization
    err := syncService.HandleUserSignup(ctx, user)
    if err != nil {
        log.Printf("Failed to handle user signup: %v", err)
    }
}
```

## Error Handling

### gRPC Error Types

```go
// Connection errors
if err != nil {
    if strings.Contains(err.Error(), "connection refused") {
        // Service unavailable
        return errors.NewServiceUnavailable("Authentication service unavailable")
    }
    if strings.Contains(err.Error(), "deadline exceeded") {
        // Request timeout
        return errors.NewRequestTimeout("Request to auth service timed out")
    }
    // Other errors
    return errors.NewInternalError(fmt.Sprintf("gRPC error: %v", err))
}
```

### Retry Logic

```go
// Implement retry with exponential backoff
func (c *AuthGRPCClient) validateTokenWithRetry(ctx context.Context, token string) (*entities.User, error) {
    var lastErr error
    for attempt := 0; attempt < c.config.MaxRetries; attempt++ {
        user, err := c.ValidateToken(ctx, token)
        if err == nil {
            return user, nil
        }

        lastErr = err
        if attempt < c.config.MaxRetries-1 {
            time.Sleep(c.config.RetryDelay * time.Duration(1<<attempt))
        }
    }
    return nil, fmt.Errorf("failed after %d attempts: %w", c.config.MaxRetries, lastErr)
}
```

## Health Checking

### Service Health Monitoring

```go
// Check health of all services
healthStatus := grpcManager.HealthCheck(ctx)

for service, err := range healthStatus {
    if err != nil {
        log.Printf("Service %s is unhealthy: %v", service, err)
    } else {
        log.Printf("Service %s is healthy", service)
    }
}
```

### Health Check Endpoint

```go
func healthCheckHandler(c *gin.Context) {
    grpcManager := c.MustGet("grpcManager").(ports.GRPCClientManager)

    healthStatus := grpcManager.GetHealthStatus()
    response := map[string]interface{}{
        "status": "ok",
        "timestamp": time.Now().Format(time.RFC3339),
        "services": healthStatus,
    }

    c.JSON(http.StatusOK, response)
}
```

## Service Discovery

### Service Registration

```go
// Register service with service registry
serviceInfo := &ports.ServiceInfo{
    ServiceID:    "loan-service-1.0.0",
    ServiceName:  "loan-service",
    Version:      "1.0.0",
    Host:         "localhost",
    Port:         8080,
    Protocol:     "http",
    Endpoints:    []string{"/api/v1/health", "/api/v1/customers"},
    Metadata:     map[string]string{"type": "loan-processing"},
    Status:       "active",
}

err := grpcManager.RegisterService(ctx, serviceInfo)
```

### Service Discovery

```go
// Get service information
authService, err := grpcManager.GetService(ctx, "auth-service")
if err != nil {
    log.Printf("Failed to get auth service info: %v", err)
} else {
    log.Printf("Auth service available at %s:%d", authService.Host, authService.Port)
}

// List all services
services, err := grpcManager.ListServices(ctx, "")
if err != nil {
    log.Printf("Failed to list services: %v", err)
} else {
    for _, service := range services {
        log.Printf("Service: %s (%s) at %s:%d",
            service.ServiceName, service.Version, service.Host, service.Port)
    }
}
```

## Testing

### Mock gRPC Clients

```go
// Create mock auth client for testing
type MockAuthGRPCClient struct {
    users map[string]*entities.User
}

func (m *MockAuthGRPCClient) ValidateToken(ctx context.Context, token string) (*entities.User, error) {
    // Mock implementation for testing
    if user, exists := m.users[token]; exists {
        return user, nil
    }
    return nil, fmt.Errorf("invalid token")
}

// Use in tests
mockAuthClient := &MockAuthGRPCClient{
    users: map[string]*entities.User{
        "valid-token": &entities.User{ID: "123", Username: "testuser"},
    },
}
```

### Integration Testing

```go
func TestGRPCAuthentication(t *testing.T) {
    // Setup gRPC server (mock or real)
    grpcServer := setupMockGRPCServer(t)
    defer grpcServer.Stop()

    // Create gRPC client
    client, err := NewAuthGRPCClient(&GRPCConfig{
        Host: "localhost",
        Port: 50051,
    })
    require.NoError(t, err)

    // Test token validation
    user, err := client.ValidateToken(context.Background(), "valid-token")
    require.NoError(t, err)
    require.Equal(t, "testuser", user.Username)
}
```

## Performance Considerations

### Connection Pooling

```go
// Use connection pooling for better performance
var (
    authConnPool    *grpc.ClientConn
    registryConnPool *grpc.ClientConn
)

func getAuthConnection() *grpc.ClientConn {
    if authConnPool == nil {
        var err error
        authConnPool, err = grpc.Dial("localhost:50051", grpc.WithInsecure())
        if err != nil {
            log.Fatalf("Failed to connect to auth service: %v", err)
        }
    }
    return authConnPool
}
```

### Timeout Management

```go
// Set appropriate timeouts
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

user, err := authClient.ValidateToken(ctx, token)
if err != nil {
    if ctx.Err() == context.DeadlineExceeded {
        return errors.NewRequestTimeout("Authentication request timed out")
    }
    return err
}
```

## Security

### TLS Configuration

```go
// For production, use TLS
creds, err := credentials.NewClientTLSFromFile("ca-cert.pem", "server-name")
if err != nil {
    log.Fatalf("Failed to load TLS credentials: %v", err)
}

conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(creds))
```

### Authentication

```go
// Add authentication to gRPC calls
authInterceptor := func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
    // Add authentication headers
    ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+apiKey)
    return invoker(ctx, method, req, reply, cc, opts...)
}

conn, err := grpc.Dial("localhost:50051",
    grpc.WithUnaryInterceptor(authInterceptor),
    grpc.WithInsecure(),
)
```

## Monitoring and Observability

### Metrics

```go
// Track gRPC call metrics
type GRPCMetrics struct {
    RequestDuration    prometheus.Histogram
    RequestCount      prometheus.Counter
    ErrorCount        prometheus.Counter
}

func (c *AuthGRPCClient) ValidateTokenWithMetrics(ctx context.Context, token string) (*entities.User, error) {
    start := time.Now()
    defer func() {
        duration := time.Since(start).Seconds()
        c.metrics.RequestDuration.Observe(duration)
        c.metrics.RequestCount.Inc()
    }()

    user, err := c.ValidateToken(ctx, token)
    if err != nil {
        c.metrics.ErrorCount.Inc()
    }
    return user, err
}
```

### Logging

```go
// Structured logging for gRPC calls
func (c *AuthGRPCClient) ValidateToken(ctx context.Context, token string) (*entities.User, error) {
    logger := log.With().
        Str("service", "auth").
        Str("method", "ValidateToken").
        Str("token_prefix", token[:8]).
        Logger()

    logger.Info().Msg("Validating token with auth service")

    user, err := c.client.ValidateToken(ctx, &auth.ValidateTokenRequest{Token: token})
    if err != nil {
        logger.Error().Err(err).Msg("Token validation failed")
        return nil, err
    }

    logger.Info().Str("user_id", user.Id).Msg("Token validation successful")
    return user, nil
}
```

## Troubleshooting

### Common Issues

1. **Connection Refused**

   - Check if the target service is running
   - Verify host and port configuration
   - Check firewall settings

2. **Timeout Errors**

   - Increase timeout values
   - Check network latency
   - Verify service responsiveness

3. **Authentication Failures**
   - Check token validity
   - Verify service credentials
   - Check TLS configuration

### Debug Commands

```bash
# Check gRPC service health
grpcurl -plaintext localhost:50051 auth.AuthService/HealthCheck

# List available services
grpcurl -plaintext localhost:50052 service_registry.ServiceRegistry/ListServices

# Test specific method
grpcurl -plaintext -d '{"token":"test-token"}' localhost:50051 auth.AuthService/ValidateToken
```

## Future Extensions

### Adding New Services

1. **Define protobuf interface** in `proto/` directory
2. **Create gRPC client** in `internal/infrastructure/grpc/`
3. **Add to client manager** in `internal/infrastructure/grpc/client_manager.go`
4. **Update configuration** in `internal/infrastructure/grpc/config.go`

### Service Mesh Integration

```go
// Future: Integrate with service mesh (e.g., Istio)
func (c *AuthGRPCClient) createConnection() (*grpc.ClientConn, error) {
    // Use service mesh discovery
    return grpc.Dial("auth-service.default.svc.cluster.local:50051",
        grpc.WithInsecure(),
        grpc.WithDefaultServiceConfig(`{"loadBalancingPolicy":"round_robin"}`),
    )
}
```

### Circuit Breaker Pattern

```go
// Future: Implement circuit breaker
type CircuitBreaker struct {
    failures    int
    threshold   int
    lastFailure time.Time
    state       string // "closed", "open", "half-open"
}

func (c *AuthGRPCClient) ValidateTokenWithCircuitBreaker(ctx context.Context, token string) (*entities.User, error) {
    if c.circuitBreaker.isOpen() {
        return nil, errors.NewServiceUnavailable("Circuit breaker is open")
    }

    user, err := c.ValidateToken(ctx, token)
    if err != nil {
        c.circuitBreaker.recordFailure()
        return nil, err
    }

    c.circuitBreaker.recordSuccess()
    return user, nil
}
```

## Conclusion

This gRPC implementation provides a robust foundation for microservice communication in the Salary Advance Loan Service. It enables:

- **External authentication** without duplicating user management
- **Service discovery** and health monitoring
- **Scalable architecture** for future service additions
- **Production-ready** error handling and monitoring

The implementation follows Go best practices and provides a clean, maintainable codebase that can easily be extended for additional services.
