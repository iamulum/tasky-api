package repository

import (
	"context"

	"tasky-api/internal/model"
)

// TaskRepository defines the interface for task data operations
type TaskRepository interface {
	// Create creates a new task
	Create(ctx context.Context, task *model.Task) error

	// FindByID finds a task by ID
	FindByID(ctx context.Context, id uint) (*model.Task, error)

	// FindByUserID finds all tasks for a user with pagination and filtering
	FindByUserID(ctx context.Context, userID uint, filter model.TaskFilter, pagination model.Pagination) ([]*model.Task, int64, error)

	// Update updates an existing task
	Update(ctx context.Context, task *model.Task) error

	// Delete deletes a task by ID
	Delete(ctx context.Context, id uint) error

	// BulkUpdateStatus updates the status of multiple tasks
	BulkUpdateStatus(ctx context.Context, userID uint, taskIDs []uint, status model.TaskStatus) (int64, error)
}
