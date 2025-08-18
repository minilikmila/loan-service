package ports

import "loan-service/internal/domain/entities"

// AuthRepository defines the interface for authentication data operations
type AuthRepository interface {
	// GetUserByID retrieves a user by ID
	// GetUserByID(userID int) (*entities.User, error)
	// GetUserByUsername retrieves a user by username
	GetUserByUsername(username string) (*entities.User, error)

	// SaveUser saves a user to the database
	SaveUser(user entities.User) error

	// UpdateUser updates a user in the database
	UpdateUser(user entities.User) error

	// IncrementLoginAttempts increments failed login attempts for a user
	IncrementLoginAttempts(username string) error

	// ResetLoginAttempts resets failed login attempts for a user
	ResetLoginAttempts(username string) error

	// GetLoginAttempts gets the number of failed login attempts for a user
	GetLoginAttempts(username string) (int, error)
}
