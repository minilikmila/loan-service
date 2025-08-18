package adapters

import (
	"context"
	"database/sql"
	"loan-service/internal/domain/entities"
	"loan-service/internal/domain/ports"
	db "loan-service/internal/infrastructure/database/generated"
)

// AuthRepositoryAdapter implements the AuthRepository port
type AuthRepositoryAdapter struct {
	db      *sql.DB
	queries *db.Queries
}

// NewAuthRepositoryAdapter creates a new auth repository adapter
func NewAuthRepositoryAdapter(dbConn *sql.DB) ports.AuthRepository {
	return &AuthRepositoryAdapter{
		db:      dbConn,
		queries: db.New(dbConn),
	}
}

// GetUserByUsername retrieves a user by username
func (ara *AuthRepositoryAdapter) GetUserByUsername(username string) (*entities.User, error) {
	ctx := context.Background()

	user, err := ara.queries.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	return &entities.User{
		ID:        user.ID,
		Username:  user.Username,
		Password:  user.Password,
		Role:      user.Role,
		Email:     user.Email,
		IsActive:  user.IsActive.Bool, // Use the Bool field of sql.NullBool
		CreatedAt: user.CreatedAt.Time,
		UpdatedAt: user.UpdatedAt.Time,
	}, nil
}

// SaveUser saves a user to the database
func (ara *AuthRepositoryAdapter) SaveUser(user entities.User) error {
	ctx := context.Background()

	params := db.CreateUserParams{
		Username:  user.Username,
		Password:  user.Password,
		Role:      user.Role,
		Email:     user.Email,
		CreatedAt: sql.NullTime{Time: user.CreatedAt, Valid: true},
		UpdatedAt: sql.NullTime{Time: user.UpdatedAt, Valid: true},
	}

	_, err := ara.queries.CreateUser(ctx, params)
	return err
}

// UpdateUser updates a user in the database
func (ara *AuthRepositoryAdapter) UpdateUser(user entities.User) error {
	ctx := context.Background()

	params := db.UpdateUserParams{
		ID:        user.ID,
		Username:  user.Username,
		Password:  user.Password,
		Role:      user.Role,
		Email:     user.Email,
		UpdatedAt: sql.NullTime{Time: user.UpdatedAt, Valid: true},
	}

	_, err := ara.queries.UpdateUser(ctx, params)
	return err
}

// IncrementLoginAttempts increments failed login attempts for a user
func (ara *AuthRepositoryAdapter) IncrementLoginAttempts(username string) error {
	ctx := context.Background()
	return ara.queries.IncrementLoginAttempts(ctx, username)
}

// ResetLoginAttempts resets failed login attempts for a user
func (ara *AuthRepositoryAdapter) ResetLoginAttempts(username string) error {
	ctx := context.Background()
	return ara.queries.ResetLoginAttempts(ctx, username)
}

// GetLoginAttempts gets the number of failed login attempts for a user
func (ara *AuthRepositoryAdapter) GetLoginAttempts(username string) (int, error) {
	ctx := context.Background()

	attempts, err := ara.queries.GetLoginAttempts(ctx, username)

	if err == sql.ErrNoRows {
		return 0, nil // No attempts found, return 0
	}
	// If there's an error other than no rows, return it
	if err != nil {
		return 0, err
	}

	if attempts.Valid {
		return int(attempts.Int32), nil
	}
	return 0, nil
}
