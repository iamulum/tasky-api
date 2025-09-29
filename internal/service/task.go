package service

import (
	"context"
	"errors"
	"fmt"

	"tasky-api/internal/model"
	"tasky-api/internal/repository"
)

var (
	// ErrNotFound is returned when a resource is not found
	ErrNotFound = errors.New("not found")
)

// TaskService defines the business logic for task operations
type TaskService interface {
	// Create creates a new task
	Create(ctx context.Context, req *model.CreateTaskRequest, userID uint) (*model.Task, error)

	// List returns a paginated list of tasks for a user
	List(ctx context.Context, userID uint, filter model.TaskFilter, pagination model.Pagination) (*model.TaskListResponse, error)

	// Get retrieves a task by ID
	Get(ctx context.Context, id, userID uint) (*model.Task, error)

	// Update updates an existing task
	Update(ctx context.Context, id, userID uint, req *model.UpdateTaskRequest) (*model.Task, error)

	// Delete removes a task
	Delete(ctx context.Context, id, userID uint) error

	// BulkUpdateStatus updates the status of multiple tasks
	BulkUpdateStatus(ctx context.Context, userID uint, req *model.BulkUpdateTaskRequest) (int64, error)
}

type taskService struct {
	taskRepo repository.TaskRepository
}

// NewTaskService creates a new task service
func NewTaskService(taskRepo repository.TaskRepository) TaskService {
	return &taskService{
		taskRepo: taskRepo,
	}
}

func (s *taskService) Create(ctx context.Context, req *model.CreateTaskRequest, userID uint) (*model.Task, error) {
	task := &model.Task{
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		Status:      model.StatusTodo, // Default status
	}

	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	return task, nil
}

func (s *taskService) List(
	ctx context.Context,
	userID uint,
	filter model.TaskFilter,
	pagination model.Pagination,
) (*model.TaskListResponse, error) {
	tasks, total, err := s.taskRepo.FindByUserID(ctx, userID, filter, pagination)
	if err != nil {
		return nil, fmt.Errorf("failed to list tasks: %w", err)
	}

	// Calculate total pages
	limit := int64(pagination.Limit)
	totalPages := (total + limit - 1) / limit

	return &model.TaskListResponse{
		Tasks:     tasks,
		Total:     int(total),
		Page:      pagination.Page,
		TotalPage: int(totalPages),
	}, nil
}

func (s *taskService) Get(ctx context.Context, id, userID uint) (*model.Task, error) {
	task, err := s.taskRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	// Ensure the task belongs to the user
	if task.UserID != userID {
		return nil, errors.New("task not found")
	}

	return task, nil
}

func (s *taskService) Update(
	ctx context.Context,
	id, userID uint,
	req *model.UpdateTaskRequest,
) (*model.Task, error) {
	// Get existing task
	task, err := s.Get(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	// Update fields if provided
	if req.Title != nil {
		task.Title = *req.Title
	}
	if req.Description != nil {
		task.Description = *req.Description
	}
	if req.Status != nil {
		task.Status = model.TaskStatus(*req.Status)
	}

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return nil, fmt.Errorf("failed to update task: %w", err)
	}

	// Return the updated task
	return s.Get(ctx, id, userID)
}

func (s *taskService) Delete(ctx context.Context, id, userID uint) error {
	// Verify task exists and belongs to user
	if _, err := s.Get(ctx, id, userID); err != nil {
		return err
	}

	return s.taskRepo.Delete(ctx, id)
}

func (s *taskService) BulkUpdateStatus(
	ctx context.Context,
	userID uint,
	req *model.BulkUpdateTaskRequest,
) (int64, error) {
	if len(req.TaskIDs) == 0 {
		return 0, nil
	}

	updated, err := s.taskRepo.BulkUpdateStatus(
		ctx,
		userID,
		req.TaskIDs,
		model.TaskStatus(req.Status),
	)
	if err != nil {
		return 0, fmt.Errorf("failed to bulk update tasks: %w", err)
	}

	return updated, nil
}
