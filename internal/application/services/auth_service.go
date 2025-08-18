package services

import (
	"errors"
	"fmt"
	"loan-service/internal/domain/entities"
	"loan-service/internal/domain/ports"
	"loan-service/internal/domain/state"
	"loan-service/internal/infrastructure/encryption"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// JWTService defines the interface for JWT operations
type JWTService interface {
	GenerateToken(user *entities.User) (string, time.Time, error)
	GenerateRefreshToken(userID uuid.UUID) (string, error)
	ValidateRefreshToken(token string) (uuid.UUID, error)
}

// AuthService handles authentication business logic
type AuthService struct {
	authRepo ports.AuthRepository
	// jwtSecret string
	jwtService JWTService
	logger     state.Logger
}

// NewAuthService creates a new authentication service
func NewAuthService(authRepo ports.AuthRepository, jwtService JWTService, logger state.Logger) *AuthService {
	return &AuthService{
		authRepo:   authRepo,
		jwtService: jwtService,
		logger:     logger,
	}
}

// Login authenticates a user and returns a JWT token
func (as *AuthService) Login(request entities.LoginRequest) (*entities.LoginResponse, error) {
	as.logger.Info("Attempting login", zap.String("username", request.Username))

	// Validate input
	if request.Username == "" || request.Password == "" {
		return nil, fmt.Errorf("username and password are required")
	}

	// Check for rate limiting
	attempts, err := as.authRepo.GetLoginAttempts(request.Username)
	if err != nil {
		return nil, errors.New("internal server error")
	}

	if attempts >= 5 {
		return nil, errors.New("account temporarily locked due to too many failed attempts")
	}

	// Get user from database
	user, err := as.authRepo.GetUserByUsername(request.Username)
	if err != nil {
		as.logger.Error("Username: Invalid credentials", "username", request.Username)
		as.authRepo.IncrementLoginAttempts(request.Username)
		return nil, errors.New("invalid credentials")
	}
	if !encryption.ComparePassword(request.Password, user.Password) {
		as.logger.Error("Password: Invalid credentials", "username", request.Username)
		// Increment login attempts on failed password match
		_ = as.authRepo.IncrementLoginAttempts(request.Username)
		return nil, errors.New("invalid credentials")
	}

	// Reset login attempts on successful login
	as.authRepo.ResetLoginAttempts(request.Username)

	// Generate JWT token
	token, expiresAt, err := as.jwtService.GenerateToken(user)
	if err != nil {
		return nil, err
	}

	return &entities.LoginResponse{
		Token:     token,
		User:      *user,
		ExpiresAt: expiresAt,
	}, nil
}

func (as *AuthService) CreateUser(user *entities.CreateUserRequest) error {
	// Hash password
	hashedPassword, err := encryption.HashPassword(user.Password)
	if err != nil {
		return err
	}
	// Create user entity
	userEntity := &entities.User{
		Username:  user.Username,
		Password:  hashedPassword,
		Role:      user.Role,
		Email:     user.Email,
		IsActive:  true, // Default to active
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return as.authRepo.SaveUser(*userEntity)
}

func (as *AuthService) SeedAdmin(username, password, email string) (*entities.User, error) {
	as.logger.Info("Seeding admin user", "username", username)

	// Try to create the admin user
	err := as.CreateUser(&entities.CreateUserRequest{
		Username: username,
		Password: password,
		Role:     entities.RoleAdmin,
		Email:    email,
	})
	if err != nil {
		as.logger.Error("Failed to seed admin user", "username", username, zap.Error(err))
		return nil, err
	}

	// Fetch the created user to return
	user, err := as.authRepo.GetUserByUsername(username)
	if err != nil {
		as.logger.Error("Failed to fetch seeded admin user", "username", username, zap.Error(err))
		return nil, err
	}

	return user, nil
}

func (as *AuthService) GetUserByUsername(username string) (*entities.User, error) {
	user, err := as.authRepo.GetUserByUsername(username)
	if err != nil {
		as.logger.Error("Failed to fetch seeded admin user", "username", username, zap.Error(err))
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}
	as.logger.Info("Fetched user by username", "username", username)

	return user, nil
}

// // RefreshToken handles token refresh requests
// func (uc *AuthService) RefreshToken(ctx context.Context, request entities.RefreshTokenRequest) (*entities.LoginResponse, error) {
// 	// Validate refresh token
// 	userID, err := uc.jwtService.ValidateRefreshToken(request.RefreshToken)
// 	if err != nil {
// 		uc.logger.Warn("Token refresh failed - invalid refresh token", "error", err.Error())
// 		return nil, fmt.Errorf("invalid refresh token")
// 	}

// 	// Get user by ID (you might need to add this method to your repository)
// 	// For now, we'll use a placeholder - in a real implementation, you'd get the user
// 	user := &entities.User{
// 		ID:       userID,
// 		Username: "user", // This should be retrieved from the database
// 		Role:     "user", // This should be retrieved from the database
// 		IsActive: true,
// 	}

// 	// Check if user is active
// 	if !user.IsActive {
// 		uc.logger.Warn("Token refresh failed - inactive user", "user_id", userID)
// 		return nil, fmt.Errorf("account is deactivated")
// 	}

// 	// Generate new JWT token
// 	token, expiresAt, err := uc.jwtService.GenerateToken(user.ID, user.Username, user.Role)
// 	if err != nil {
// 		uc.logger.Error("Failed to generate new JWT token", "user_id", userID, "error", err.Error())
// 		return nil, fmt.Errorf("failed to generate new authentication token")
// 	}

// 	// Generate new refresh token
// 	refreshToken, err := uc.jwtService.GenerateRefreshToken(user.ID)
// 	if err != nil {
// 		uc.logger.Error("Failed to generate new refresh token", "user_id", userID, "error", err.Error())
// 		return nil, fmt.Errorf("failed to generate new refresh token")
// 	}

// 	uc.logger.Info("Token refreshed successfully", "user_id", userID)

// 	return &entities.LoginResponse{
// 		Token:        token,
// 		RefreshToken: refreshToken,
// 		ExpiresAt:    expiresAt,
// 		User:         *user,
// 	}, nil
// }
