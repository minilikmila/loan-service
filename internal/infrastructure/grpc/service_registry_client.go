package grpc

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"

	"loan-service/internal/domain/ports"
	"loan-service/proto/service_registry"
)

// ServiceRegistryGRPCClient implements the ServiceRegistryClient interface
type ServiceRegistryGRPCClient struct {
	client service_registry.ServiceRegistryClient
	conn   *grpc.ClientConn
	config *GRPCConfig
}

// NewServiceRegistryGRPCClient creates a new service registry gRPC client
func NewServiceRegistryGRPCClient(config *GRPCConfig) (ports.ServiceRegistryClient, error) {
	// Set default keepalive parameters
	keepaliveParams := keepalive.ClientParameters{
		Time:                30 * time.Second,
		Timeout:             5 * time.Second,
		PermitWithoutStream: true,
	}

	// Create gRPC connection
	conn, err := grpc.Dial(
		fmt.Sprintf("%s:%d", config.Host, config.Port),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithKeepaliveParams(keepaliveParams),
		grpc.WithBlock(),
		grpc.WithTimeout(config.DialTimeout),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to service registry: %w", err)
	}

	client := service_registry.NewServiceRegistryClient(conn)

	return &ServiceRegistryGRPCClient{
		client: client,
		conn:   conn,
		config: config,
	}, nil
}

// RegisterService registers this service with the service registry
func (c *ServiceRegistryGRPCClient) RegisterService(ctx context.Context, serviceInfo *ports.ServiceInfo) error {
	ctx, cancel := context.WithTimeout(ctx, c.config.RequestTimeout)
	defer cancel()

	// Convert domain service info to protobuf
	pbServiceInfo := &service_registry.ServiceInfo{
		ServiceId:     serviceInfo.ServiceID,
		ServiceName:   serviceInfo.ServiceName,
		Version:       serviceInfo.Version,
		Host:          serviceInfo.Host,
		Port:          int32(serviceInfo.Port),
		Protocol:      serviceInfo.Protocol,
		Endpoints:     serviceInfo.Endpoints,
		Metadata:      serviceInfo.Metadata,
		Status:        serviceInfo.Status,
		LastHeartbeat: serviceInfo.LastHeartbeat,
		RegisteredAt:  serviceInfo.RegisteredAt,
	}

	request := &service_registry.RegisterServiceRequest{
		Service: pbServiceInfo,
	}

	response, err := c.client.RegisterService(ctx, request)
	if err != nil {
		return fmt.Errorf("failed to register service: %w", err)
	}

	if !response.Success {
		return fmt.Errorf("failed to register service: %s", response.Error)
	}

	return nil
}

// UnregisterService unregisters this service from the service registry
func (c *ServiceRegistryGRPCClient) UnregisterService(ctx context.Context, serviceID string) error {
	ctx, cancel := context.WithTimeout(ctx, c.config.RequestTimeout)
	defer cancel()

	request := &service_registry.UnregisterServiceRequest{
		ServiceId: serviceID,
	}

	response, err := c.client.UnregisterService(ctx, request)
	if err != nil {
		return fmt.Errorf("failed to unregister service: %w", err)
	}

	if !response.Success {
		return fmt.Errorf("failed to unregister service: %s", response.Error)
	}

	return nil
}

// GetService retrieves information about a specific service
func (c *ServiceRegistryGRPCClient) GetService(ctx context.Context, serviceName string) (*ports.ServiceInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.RequestTimeout)
	defer cancel()

	request := &service_registry.GetServiceRequest{
		ServiceName: serviceName,
	}

	response, err := c.client.GetService(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("failed to get service: %w", err)
	}

	if response.Error != "" {
		return nil, fmt.Errorf("error getting service: %s", response.Error)
	}

	if response.Service == nil {
		return nil, fmt.Errorf("service not found")
	}

	// Convert protobuf service info to domain
	serviceInfo := &ports.ServiceInfo{
		ServiceID:     response.Service.ServiceId,
		ServiceName:   response.Service.ServiceName,
		Version:       response.Service.Version,
		Host:          response.Service.Host,
		Port:          int(response.Service.Port),
		Protocol:      response.Service.Protocol,
		Endpoints:     response.Service.Endpoints,
		Metadata:      response.Service.Metadata,
		Status:        response.Service.Status,
		LastHeartbeat: response.Service.LastHeartbeat,
		RegisteredAt:  response.Service.RegisteredAt,
	}

	return serviceInfo, nil
}

// ListServices lists all available services
func (c *ServiceRegistryGRPCClient) ListServices(ctx context.Context, filter string) ([]*ports.ServiceInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.RequestTimeout)
	defer cancel()

	request := &service_registry.ListServicesRequest{
		Filter: filter,
	}

	response, err := c.client.ListServices(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("failed to list services: %w", err)
	}

	if response.Error != "" {
		return nil, fmt.Errorf("error listing services: %s", response.Error)
	}

	var services []*ports.ServiceInfo
	for _, pbService := range response.Services {
		service := &ports.ServiceInfo{
			ServiceID:     pbService.ServiceId,
			ServiceName:   pbService.ServiceName,
			Version:       pbService.Version,
			Host:          pbService.Host,
			Port:          int(pbService.Port),
			Protocol:      pbService.Protocol,
			Endpoints:     pbService.Endpoints,
			Metadata:      pbService.Metadata,
			Status:        pbService.Status,
			LastHeartbeat: pbService.LastHeartbeat,
			RegisteredAt:  pbService.RegisteredAt,
		}
		services = append(services, service)
	}

	return services, nil
}

// HealthCheck checks the health of the service registry
func (c *ServiceRegistryGRPCClient) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, c.config.RequestTimeout)
	defer cancel()

	request := &service_registry.HealthCheckRequest{}

	response, err := c.client.HealthCheck(ctx, request)
	if err != nil {
		return fmt.Errorf("failed to check service registry health: %w", err)
	}

	if response.Status != "ok" {
		return fmt.Errorf("service registry health check failed: %s", response.Status)
	}

	return nil
}

// Close closes the gRPC connection
func (c *ServiceRegistryGRPCClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
