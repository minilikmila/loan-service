package services

import (
	"context"
	"fmt"
	"time"

	"loan-service/internal/domain/entities"
	"loan-service/internal/domain/ports"
)

// SyncService handles synchronization with external services
type SyncService struct {
	authClient  ports.AuthGRPCClient
	userRepo    ports.UserRepository
	grpcManager ports.GRPCClientManager
}

// NewSyncService creates a new synchronization service
func NewSyncService(
	authClient ports.AuthGRPCClient,
	userRepo ports.UserRepository,
	grpcManager ports.GRPCClientManager,
) *SyncService {
	return &SyncService{
		authClient:  authClient,
		userRepo:    userRepo,
		grpcManager: grpcManager,
	}
}

// SyncUserFromAuthService synchronizes a user from the authentication service
func (s *SyncService) SyncUserFromAuthService(ctx context.Context, userID string) error {
	// Get user from authentication service
	authUser, err := s.authClient.GetUserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user from auth service: %w", err)
	}

	// Check if user already exists locally
	existingUser, err := s.userRepo.GetUserByID(userID)
	if err != nil && !isNotFoundError(err) {
		return fmt.Errorf("failed to check existing user: %w", err)
	}

	if existingUser != nil {
		// Update existing user
		return s.updateLocalUser(ctx, existingUser, authUser)
	}

	// Create new user locally
	return s.createLocalUser(ctx, authUser)
}

// SyncUserToAuthService synchronizes a local user to the authentication service
func (s *SyncService) SyncUserToAuthService(ctx context.Context, userID string) error {
	// Get user from local repository
	localUser, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return fmt.Errorf("failed to get local user: %w", err)
	}

	// Sync to authentication service
	err = s.authClient.CreateUser(ctx, localUser)
	if err != nil {
		return fmt.Errorf("failed to sync user to auth service: %w", err)
	}

	return nil
}

// SyncAllUsers synchronizes all users between local and auth service
func (s *SyncService) SyncAllUsers(ctx context.Context) error {
	// Get all local users
	localUsers, err := s.userRepo.GetAllUsers()
	if err != nil {
		return fmt.Errorf("failed to get local users: %w", err)
	}

	var syncErrors []error

	// Sync each user
	for _, user := range localUsers {
		if err := s.SyncUserToAuthService(ctx, user.ID.String()); err != nil {
			syncErrors = append(syncErrors, fmt.Errorf("failed to sync user %s: %w", user.ID, err))
		}
	}

	if len(syncErrors) > 0 {
		return fmt.Errorf("sync completed with errors: %v", syncErrors)
	}

	return nil
}

// HandleUserSignup handles user signup synchronization
func (s *SyncService) HandleUserSignup(ctx context.Context, user *entities.User) error {
	// First, save user locally
	if err := s.userRepo.SaveUser(user); err != nil {
		return fmt.Errorf("failed to save user locally: %w", err)
	}

	// Then, sync to authentication service
	if err := s.authClient.CreateUser(ctx, user); err != nil {
		// Log error but don't fail - we can retry later
		// In production, you might want to use a message queue for retry logic
		fmt.Printf("Warning: Failed to sync user to auth service: %v\n", err)
	}

	return nil
}

// HandleUserUpdate handles user update synchronization
func (s *SyncService) HandleUserUpdate(ctx context.Context, user *entities.User) error {
	// Update user locally
	if err := s.userRepo.UpdateUser(user); err != nil {
		return fmt.Errorf("failed to update user locally: %w", err)
	}

	// Sync to authentication service
	if err := s.authClient.UpdateUser(ctx, user); err != nil {
		// Log error but don't fail - we can retry later
		fmt.Printf("Warning: Failed to sync user update to auth service: %v\n", err)
	}

	return nil
}

// HandleUserDeletion handles user deletion synchronization
func (s *SyncService) HandleUserDeletion(ctx context.Context, userID string) error {
	// Delete user locally
	if err := s.userRepo.DeleteUser(userID); err != nil {
		return fmt.Errorf("failed to delete user locally: %w", err)
	}

	// Sync to authentication service
	if err := s.authClient.DeleteUser(ctx, userID); err != nil {
		// Log error but don't fail - we can retry later
		fmt.Printf("Warning: Failed to sync user deletion to auth service: %v\n", err)
	}

	return nil
}

// createLocalUser creates a new user in the local repository
func (s *SyncService) createLocalUser(ctx context.Context, authUser *entities.User) error {
	// Set timestamps
	now := time.Now()
	authUser.CreatedAt = now
	authUser.UpdatedAt = now

	// Save user locally
	return s.userRepo.SaveUser(authUser)
}

// updateLocalUser updates an existing user in the local repository
func (s *SyncService) updateLocalUser(ctx context.Context, existingUser, authUser *entities.User) error {
	// Update fields that might have changed
	existingUser.Username = authUser.Username
	existingUser.Email = authUser.Email
	existingUser.Role = authUser.Role
	existingUser.IsActive = authUser.IsActive
	existingUser.UpdatedAt = time.Now()

	// Update user locally
	return s.userRepo.UpdateUser(existingUser)
}

// isNotFoundError checks if an error indicates a resource was not found
func isNotFoundError(err error) bool {
	// This is a simple check - in production, you might want to use specific error types
	return err != nil && (err.Error() == "user not found" || err.Error() == "record not found")
}

// GetSyncStatus returns the synchronization status
func (s *SyncService) GetSyncStatus(ctx context.Context) map[string]interface{} {
	status := map[string]interface{}{
		"timestamp": time.Now().Format(time.RFC3339),
		"services":  make(map[string]interface{}),
	}

	// Check auth service health
	if err := s.authClient.HealthCheck(ctx); err != nil {
		status["services"].(map[string]interface{})["auth_service"] = map[string]interface{}{
			"status": "unhealthy",
			"error":  err.Error(),
		}
	} else {
		status["services"].(map[string]interface{})["auth_service"] = map[string]interface{}{
			"status": "healthy",
		}
	}

	// Check service registry health if available
	if s.grpcManager != nil {
		healthStatus := s.grpcManager.GetHealthStatus()
		for service, err := range healthStatus {
			if err != nil {
				status["services"].(map[string]interface{})[service] = map[string]interface{}{
					"status": "unhealthy",
					"error":  err.Error(),
				}
			} else {
				status["services"].(map[string]interface{})[service] = map[string]interface{}{
					"status": "healthy",
				}
			}
		}
	}

	return status
}
