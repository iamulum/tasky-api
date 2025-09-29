package repository

import "tasky-api/internal/model"

// UserRepository defines the interface for user data access operations
type UserRepository interface {
	// Create creates a new user
	Create(user *model.User) error
	// FindByEmail finds a user by email
	FindByEmail(email string) (*model.User, error)
	// FindByID finds a user by ID
	FindByID(id uint) (*model.User, error)
}
