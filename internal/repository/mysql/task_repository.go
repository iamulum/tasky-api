package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
	"tasky-api/internal/model"
)

type taskRepository struct {
	db *sqlx.DB
}

// NewTaskRepository creates a new MySQL task repository
func NewTaskRepository(db *sqlx.DB) *taskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Create(ctx context.Context, task *model.Task) error {
	query := `
		INSERT INTO tasks (user_id, title, description, status)
		VALUES (?, ?, ?, ?)
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		task.UserID,
		task.Title,
		task.Description,
		task.Status,
	)
	if err != nil {
		return fmt.Errorf("failed to create tas: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert ID: %w", err)
	}

	task.ID = uint(id)
	return nil
}

func (r *taskRepository) FindByID(ctx context.Context, id uint) (*model.Task, error) {
	query := `
		SELECT id, user_id, title, description, status, created_at, updated_at
		FROM tasks
		WHERE id = ?
	`

	var task model.Task
	err := r.db.GetContext(ctx, &task, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	return &task, nil
}

func (r *taskRepository) FindByUserID(
	ctx context.Context,
	userID uint,
	filter model.TaskFilter,
	pagination model.Pagination,
) ([]*model.Task, int64, error) {
	var tasks []*model.Task
	var args []interface{}

	// Base query
	query := `
		SELECT id, user_id, title, description, status, created_at, updated_at
		FROM tasks
		WHERE user_id = ?
	`
	args = append(args, userID)

	// Apply filters
	if filter.Status != nil {
		query += " AND status = ?"
		args = append(args, *filter.Status)
	}

	if filter.Title != nil {
		query += " AND title LIKE ?"
		args = append(args, "%"+*filter.Title+"%")
	}

	// Get total count for pagination
	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM (%s) AS count_query", query)
	err := r.db.GetContext(ctx, &total, countQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count tasks: %w", err)
	}

	// Apply pagination
	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, pagination.Limit, pagination.Offset())

	// Execute query
	err = r.db.SelectContext(ctx, &tasks, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get tasks: %w", err)
	}

	return tasks, total, nil
}

func (r *taskRepository) Update(ctx context.Context, task *model.Task) error {
	query := `
		UPDATE tasks
		SET title = :title,
		    description = :description,
		    status = :status,
		    updated_at = NOW()
		WHERE id = :id AND user_id = :user_id
	`

	result, err := r.db.NamedExecContext(ctx, query, task)
	if err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task not found or not owned by user")
	}

	return nil
}

func (r *taskRepository) Delete(ctx context.Context, id uint) error {
	query := `DELETE FROM tasks WHERE id = ?`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}

func (r *taskRepository) BulkUpdateStatus(
	ctx context.Context,
	userID uint,
	taskIDs []uint,
	status model.TaskStatus,
) (int64, error) {
	if len(taskIDs) == 0 {
		return 0, nil
	}

	// Build the IN clause with placeholders
	placeholders := make([]string, len(taskIDs))
	args := make([]interface{}, 0, len(taskIDs)+2)
	
	for i, id := range taskIDs {
		placeholders[i] = "?"
		args = append(args, id)
	}

	args = append(args, userID, status)

	query := fmt.Sprintf(
		`UPDATE tasks SET status = ?, updated_at = NOW() 
		  WHERE id IN (%s) AND user_id = ?`,
		strings.Join(placeholders, ","),
	)

	// Add the status as the first parameter
	args = append([]interface{}{status}, args...)

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("failed to bulk update tasks: %w", err)
	}

	return result.RowsAffected()
}
