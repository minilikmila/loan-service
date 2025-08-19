package ports

import "loan-service/internal/domain/entities"

// UserRepository defines the interface for user data operations
type UserRepository interface {
	// SaveUser saves a user to the database
	SaveUser(user *entities.User) error

	// GetUserByID retrieves a user by ID
	GetUserByID(userID string) (*entities.User, error)

	// GetUserByUsername retrieves a user by username
	GetUserByUsername(username string) (*entities.User, error)

	// GetUserByEmail retrieves a user by email
	GetUserByEmail(email string) (*entities.User, error)

	// GetAllUsers retrieves all users
	GetAllUsers() ([]entities.User, error)

	// UpdateUser updates a user
	UpdateUser(user *entities.User) error

	// DeleteUser deletes a user
	DeleteUser(userID string) error

	// GetUsersByRole retrieves users by role
	GetUsersByRole(role string) ([]entities.User, error)

	// CountUsers returns the total number of users
	CountUsers() (int64, error)
}
