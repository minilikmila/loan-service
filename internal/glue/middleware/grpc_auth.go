package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"loan-service/internal/domain/entities"
	"loan-service/internal/domain/ports"
	"loan-service/pkg/errors"

	"github.com/gin-gonic/gin"
)

// GRPCAuthMiddleware provides authentication using external gRPC service
type GRPCAuthMiddleware struct {
	authClient ports.AuthGRPCClient
	timeout    time.Duration
}

// NewGRPCAuthMiddleware creates a new gRPC-based authentication middleware
func NewGRPCAuthMiddleware(authClient ports.AuthGRPCClient, timeout time.Duration) *GRPCAuthMiddleware {
	return &GRPCAuthMiddleware{
		authClient: authClient,
		timeout:    timeout,
	}
}

// AuthRequired middleware that requires valid authentication
func (m *GRPCAuthMiddleware) AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract token from Authorization header
		token, err := m.extractToken(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, errors.NewUnauthorized(err.Error()))
			c.Abort()
			return
		}

		// Validate token with external auth service
		user, err := m.validateToken(c.Request.Context(), token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, errors.NewUnauthorized("Invalid or expired token"))
			c.Abort()
			return
		}

		// Store user information in context
		c.Set("user", user)
		c.Set("userID", user.ID)
		c.Set("username", user.Username)
		c.Set("userRole", user.Role)

		c.Next()
	}
}

// RoleRequired middleware that requires specific user roles
func (m *GRPCAuthMiddleware) RoleRequired(allowedRoles []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// First, ensure user is authenticated
		userInterface, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, errors.NewUnauthorized("User not authenticated"))
			c.Abort()
			return
		}

		user, ok := userInterface.(*entities.User)
		if !ok {
			c.JSON(http.StatusInternalServerError, errors.NewInternalError("Invalid user context"))
			c.Abort()
			return
		}

		// Check if user has required role
		hasRole := false
		for _, role := range allowedRoles {
			if user.Role == role {
				hasRole = true
				break
			}
		}

		if !hasRole {
			c.JSON(http.StatusForbidden, errors.NewForbidden(fmt.Sprintf("Insufficient permissions. Required roles: %v", allowedRoles)))
			c.Abort()
			return
		}

		c.Next()
	}
}

// extractToken extracts the JWT token from the Authorization header
func (m *GRPCAuthMiddleware) extractToken(c *gin.Context) (string, error) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return "", fmt.Errorf("authorization header is required")
	}

	// Check if the header starts with "Bearer "
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return "", fmt.Errorf("authorization header must start with 'Bearer '")
	}

	// Extract the token part (remove "Bearer " prefix)
	token := strings.TrimPrefix(authHeader, "Bearer ")
	if token == "" {
		return "", fmt.Errorf("token is empty")
	}

	return token, nil
}

// validateToken validates the token with the external authentication service
func (m *GRPCAuthMiddleware) validateToken(ctx context.Context, token string) (*entities.User, error) {
	// Create context with timeout
	ctx, cancel := context.WithTimeout(ctx, m.timeout)
	defer cancel()

	// Validate token with external auth service
	user, err := m.authClient.ValidateToken(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("token validation failed: %w", err)
	}

	// Additional validation checks
	if user == nil {
		return nil, fmt.Errorf("no user information returned")
	}

	if !user.IsActive {
		return nil, fmt.Errorf("user account is inactive")
	}

	return user, nil
}

// GetUserFromContext extracts user information from the Gin context
func GetUserFromContext(c *gin.Context) (*entities.User, error) {
	userInterface, exists := c.Get("user")
	if !exists {
		return nil, fmt.Errorf("user not found in context")
	}

	user, ok := userInterface.(*entities.User)
	if !ok {
		return nil, fmt.Errorf("invalid user type in context")
	}

	return user, nil
}

// GetUserIDFromContext extracts user ID from the Gin context
func GetUserIDFromContext(c *gin.Context) (string, error) {
	userIDInterface, exists := c.Get("userID")
	if !exists {
		return "", fmt.Errorf("user ID not found in context")
	}

	userID, ok := userIDInterface.(string)
	if !ok {
		return "", fmt.Errorf("invalid user ID type in context")
	}

	return userID, nil
}

// GetUserRoleFromContext extracts user role from the Gin context
func GetUserRoleFromContext(c *gin.Context) (string, error) {
	roleInterface, exists := c.Get("userRole")
	if !exists {
		return "", fmt.Errorf("user role not found in context")
	}

	role, ok := roleInterface.(string)
	if !ok {
		return "", fmt.Errorf("invalid user role type in context")
	}

	return role, nil
}
