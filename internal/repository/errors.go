package repository

import "errors"

var (
	// ErrNotFound is returned when a record is not found
	ErrNotFound = errors.New("not found")
	// ErrEmailAlreadyExists is returned when trying to create a user with an existing email
	ErrEmailAlreadyExists = errors.New("email already exists")
)
