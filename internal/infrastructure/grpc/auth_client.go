package grpc

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"

	"loan-service/internal/domain/entities"
	"loan-service/internal/domain/ports"
	"loan-service/proto/auth"
)

// AuthGRPCClient implements the AuthGRPCClient interface
type AuthGRPCClient struct {
	client auth.AuthServiceClient
	conn   *grpc.ClientConn
	config *GRPCConfig
}

// NewAuthGRPCClient creates a new authentication gRPC client
func NewAuthGRPCClient(config *GRPCConfig) (ports.AuthGRPCClient, error) {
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
		return nil, fmt.Errorf("failed to connect to auth service: %w", err)
	}

	client := auth.NewAuthServiceClient(conn)

	return &AuthGRPCClient{
		client: client,
		conn:   conn,
		config: config,
	}, nil
}

// ValidateToken validates a JWT token with the authentication service
func (c *AuthGRPCClient) ValidateToken(ctx context.Context, token string) (*entities.User, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.RequestTimeout)
	defer cancel()

	request := &auth.ValidateTokenRequest{
		Token: token,
	}

	response, err := c.client.ValidateToken(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("failed to validate token: %w", err)
	}

	if !response.Valid {
		return nil, fmt.Errorf("invalid token: %s", response.Error)
	}

	if response.User == nil {
		return nil, fmt.Errorf("no user information returned")
	}

	// Convert protobuf user to domain user
	user := &entities.User{
		ID:        response.User.Id,
		Username:  response.User.Username,
		Email:     response.User.Email,
		Role:      response.User.Role,
		IsActive:  response.User.IsActive,
		CreatedAt: parseTime(response.User.CreatedAt),
		UpdatedAt: parseTime(response.User.UpdatedAt),
	}

	return user, nil
}

// GetUserByID retrieves user information by ID from the authentication service
func (c *AuthGRPCClient) GetUserByID(ctx context.Context, userID string) (*entities.User, error) {
	ctx, cancel := context.WithTimeout(ctx, c.config.RequestTimeout)
	defer cancel()

	request := &auth.GetUserByIDRequest{
		UserId: userID,
	}

	response, err := c.client.GetUserByID(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}

	if response.Error != "" {
		return nil, fmt.Errorf("error getting user: %s", response.Error)
	}

	if response.User == nil {
		return nil, fmt.Errorf("user not found")
	}

	// Convert protobuf user to domain user
	user := &entities.User{
		ID:        response.User.Id,
		Username:  response.User.Username,
		Email:     response.User.Email,
		Role:      response.User.Role,
		IsActive:  response.User.IsActive,
		CreatedAt: parseTime(response.User.CreatedAt),
		UpdatedAt: parseTime(response.User.UpdatedAt),
	}

	return user, nil
}

// CreateUser creates a user in the authentication service (for signup sync)
func (c *AuthGRPCClient) CreateUser(ctx context.Context, user *entities.User) error {
	ctx, cancel := context.WithTimeout(ctx, c.config.RequestTimeout)
	defer cancel()

	// Convert domain user to protobuf user
	pbUser := &auth.User{
		Id:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Role:      user.Role,
		IsActive:  user.IsActive,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
		UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
	}

	request := &auth.CreateUserRequest{
		User: pbUser,
	}

	response, err := c.client.CreateUser(ctx, request)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	if response.Error != "" {
		return fmt.Errorf("error creating user: %s", response.Error)
	}

	return nil
}

// UpdateUser updates user information in the authentication service
func (c *AuthGRPCClient) UpdateUser(ctx context.Context, user *entities.User) error {
	ctx, cancel := context.WithTimeout(ctx, c.config.RequestTimeout)
	defer cancel()

	// Convert domain user to protobuf user
	pbUser := &auth.User{
		Id:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Role:      user.Role,
		IsActive:  user.IsActive,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
		UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
	}

	request := &auth.UpdateUserRequest{
		User: pbUser,
	}

	response, err := c.client.UpdateUser(ctx, request)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	if response.Error != "" {
		return fmt.Errorf("error updating user: %s", response.Error)
	}

	return nil
}

// DeleteUser deletes a user from the authentication service
func (c *AuthGRPCClient) DeleteUser(ctx context.Context, userID string) error {
	ctx, cancel := context.WithTimeout(ctx, c.config.RequestTimeout)
	defer cancel()

	request := &auth.DeleteUserRequest{
		UserId: userID,
	}

	response, err := c.client.DeleteUser(ctx, request)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if !response.Success {
		return fmt.Errorf("error deleting user: %s", response.Error)
	}

	return nil
}

// HealthCheck checks the health of the authentication service
func (c *AuthGRPCClient) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, c.config.RequestTimeout)
	defer cancel()

	request := &auth.HealthCheckRequest{}

	response, err := c.client.HealthCheck(ctx, request)
	if err != nil {
		return fmt.Errorf("failed to check auth service health: %w", err)
	}

	if response.Status != "ok" {
		return fmt.Errorf("auth service health check failed: %s", response.Status)
	}

	return nil
}

// Close closes the gRPC connection
func (c *AuthGRPCClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// parseTime parses a time string from protobuf
func parseTime(timeStr string) time.Time {
	if timeStr == "" {
		return time.Time{}
	}

	parsed, err := time.Parse(time.RFC3339, timeStr)
	if err != nil {
		// Try parsing as Unix timestamp
		if timestamp, err := time.Parse(time.UnixDate, timeStr); err == nil {
			return timestamp
		}
		return time.Time{}
	}

	return parsed
}
