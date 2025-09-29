package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"tasky-api/internal/api/response"
	"tasky-api/internal/api/validator"
	"tasky-api/internal/model"
	"tasky-api/internal/service"

	"github.com/go-chi/chi/v5"

	apiMiddleware "tasky-api/internal/api/middleware"
)

type TaskHandler struct {
	taskService service.TaskService
}

// NewTaskHandler creates a new task handler
func NewTaskHandler(taskService service.TaskService) *TaskHandler {
	return &TaskHandler{
		taskService: taskService,
	}
}

// RegisterRoutes registers task routes
func (h *TaskHandler) RegisterRoutes(r chi.Router) {
	r.Route("/tasks", func(r chi.Router) {
		r.Get("/", h.ListTasks)
		r.Post("/", h.CreateTask)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.GetTask)
			r.Put("/", h.UpdateTask)
			r.Delete("/", h.DeleteTask)
		})
		r.Patch("/bulk", h.BulkUpdateStatus)
	})
}

// CreateTask handles task creation
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := getUserIDFromContext(ctx)

	var req model.CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate request
	if errs := validator.Validate(req); len(errs) > 0 {
		response.ValidationError(w, errs)
		return
	}

	task, err := h.taskService.Create(ctx, &req, userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create task")
		return
	}

	response.JSON(w, http.StatusCreated, task)
}

// ListTasks handles listing tasks with pagination and filtering
func (h *TaskHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := getUserIDFromContext(ctx)

	// Parse pagination
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	switch {
	case limit <= 0:
		limit = 10
	case limit > 100:
		limit = 100
	}

	pagination := model.Pagination{
		Page:  page,
		Limit: limit,
	}

	// Parse filters
	status := r.URL.Query().Get("status")
	title := r.URL.Query().Get("title")

	filter := model.TaskFilter{}
	if status != "" {
		filter.Status = &status
	}
	if title != "" {
		filter.Title = &title
	}

	tasks, err := h.taskService.List(ctx, userID, filter, pagination)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch tasks")
		return
	}

	response.JSON(w, http.StatusOK, tasks)
}

// GetTask handles getting a single task
func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := getUserIDFromContext(ctx)

	taskID, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid task ID")
		return
	}

	task, err := h.taskService.Get(ctx, uint(taskID), userID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Task not found")
		} else {
			response.Error(w, http.StatusInternalServerError, "Failed to fetch task")
		}
		return
	}

	response.JSON(w, http.StatusOK, task)
}

// UpdateTask handles updating a task
func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := getUserIDFromContext(ctx)

	taskID, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid task ID")
		return
	}

	var req model.UpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate request
	if errs := validator.Validate(req); len(errs) > 0 {
		response.ValidationError(w, errs)
		return
	}

	task, err := h.taskService.Update(ctx, uint(taskID), userID, &req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Task not found")
		} else {
			response.Error(w, http.StatusInternalServerError, "Failed to update task")
		}
		return
	}

	response.JSON(w, http.StatusOK, task)
}

// DeleteTask handles deleting a task
func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := getUserIDFromContext(ctx)

	taskID, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 32)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid task ID")
		return
	}

	if err := h.taskService.Delete(ctx, uint(taskID), userID); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Task not found")
		} else {
			response.Error(w, http.StatusInternalServerError, "Failed to delete task")
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// BulkUpdateStatus handles bulk updating task statuses
func (h *TaskHandler) BulkUpdateStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := getUserIDFromContext(ctx)

	var req model.BulkUpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate request
	if errs := validator.Validate(req); len(errs) > 0 {
		response.ValidationError(w, errs)
		return
	}

	updated, err := h.taskService.BulkUpdateStatus(ctx, userID, &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update tasks")
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"updated_count": updated,
	})
}

// getUserIDFromContext extracts user ID from context
func getUserIDFromContext(ctx context.Context) uint {
	return apiMiddleware.GetUserIDFromContext(ctx)
}
