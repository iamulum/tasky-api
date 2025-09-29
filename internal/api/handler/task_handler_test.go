package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"tasky-api/internal/api/handler"
	"tasky-api/internal/model"
)

type mockTaskService struct {
	mock.Mock
}

func (m *mockTaskService) Create(ctx context.Context, req *model.CreateTaskRequest, userID uint) (*model.Task, error) {
	args := m.Called(ctx, req, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Task), args.Error(1)
}

func (m *mockTaskService) Get(ctx context.Context, id, userID uint) (*model.Task, error) {
	args := m.Called(ctx, id, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Task), args.Error(1)
}

func (m *mockTaskService) List(ctx context.Context, userID uint, filter model.TaskFilter, pagination model.Pagination) (*model.TaskListResponse, error) {
	args := m.Called(ctx, userID, filter, pagination)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.TaskListResponse), args.Error(1)
}

func (m *mockTaskService) Update(ctx context.Context, id, userID uint, req *model.UpdateTaskRequest) (*model.Task, error) {
	args := m.Called(ctx, id, userID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Task), args.Error(1)
}

func (m *mockTaskService) Delete(ctx context.Context, id, userID uint) error {
	args := m.Called(ctx, id, userID)
	return args.Error(0)
}

func (m *mockTaskService) BulkUpdateStatus(ctx context.Context, userID uint, req *model.BulkUpdateTaskRequest) (int64, error) {
	args := m.Called(ctx, userID, req)
	return args.Get(0).(int64), args.Error(1)
}

func TestTaskHandler_CreateTask(t *testing.T) {
	mockSvc := new(mockTaskService)
	h := handler.NewTaskHandler(mockSvc)

	tests := []struct {
		name           string
		request        model.CreateTaskRequest
		setupMock     func()
		expectedStatus int
		expectedBody   string
	}{
		{
			name: "successful task creation",
			request: model.CreateTaskRequest{
				Title:       "Test Task",
				Description: "Test Description",
			},
			setupMock: func() {
				mockSvc.On("Create", mock.Anything, &model.CreateTaskRequest{
					Title:       "Test Task",
					Description: "Test Description",
				}, uint(1)).Return(&model.Task{
					ID:          1,
					UserID:      1,
					Title:       "Test Task",
					Description: "Test Description",
					Status:      "todo",
				}, nil)
			},
			expectedStatus: http.StatusCreated,
			expectedBody:   `{"status":"Created","data":{"id":1,"user_id":1,"title":"Test Task","description":"Test Description","status":"todo","created_at":"0001-01-01T00:00:00Z","updated_at":"0001-01-01T00:00:00Z"}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc.ExpectedCalls = nil
			tt.setupMock()

			// Create request body
			body, err := json.Marshal(tt.request)
			assert.NoError(t, err)

			req, err := http.NewRequest(http.MethodPost, "/tasks", bytes.NewBuffer(body))
			assert.NoError(t, err)

			// Add user ID to context
			ctx := context.WithValue(req.Context(), "userID", uint(1))
			req = req.WithContext(ctx)

			rr := httptest.NewRecorder()
			handler := http.HandlerFunc(h.CreateTask)

			handler.ServeHTTP(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)
			assert.JSONEq(t, tt.expectedBody, rr.Body.String())

			mockSvc.AssertExpectations(t)
		})
	}
}

func TestTaskHandler_GetTask(t *testing.T) {
	mockSvc := new(mockTaskService)
	h := handler.NewTaskHandler(mockSvc)

	tests := []struct {
		name           string
		taskID         string
		setupMock     func()
		expectedStatus int
		expectedBody   string
	}{
		{
			name:   "task found",
			taskID: "1",
			setupMock: func() {
				mockSvc.On("Get", mock.Anything, uint(1), uint(1)).
					Return(&model.Task{
						ID:          1,
						UserID:      1,
						Title:       "Test Task",
						Description: "Test Description",
						Status:      "todo",
						CreatedAt:   time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
						UpdatedAt:   time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
					}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `{"status":"OK","data":{"id":1,"user_id":1,"title":"Test Task","description":"Test Description","status":"todo","created_at":"2023-01-01T00:00:00Z","updated_at":"2023-01-01T00:00:00Z"}}`,
		},
		{
			name:   "task not found",
			taskID: "999",
			setupMock: func() {
				mockSvc.On("Get", mock.Anything, uint(999), uint(1)).
					Return((*model.Task)(nil), model.ErrNotFound)
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   `{"status":"Internal Server Error","message":"Failed to fetch task"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc.ExpectedCalls = nil
			tt.setupMock()

			req, err := http.NewRequest(http.MethodGet, "/tasks/"+tt.taskID, nil)
			assert.NoError(t, err)

			// Add user ID to context
			ctx := context.WithValue(req.Context(), "userID", uint(1))
			req = req.WithContext(ctx)

			// Set URL parameters
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", tt.taskID)
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			rr := httptest.NewRecorder()
			handler := http.HandlerFunc(h.GetTask)

			handler.ServeHTTP(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)
			assert.JSONEq(t, tt.expectedBody, rr.Body.String())

			mockSvc.AssertExpectations(t)
		})
	}
}

func TestTaskHandler_ListTasks(t *testing.T) {
	mockSvc := new(mockTaskService)
	h := handler.NewTaskHandler(mockSvc)

	tests := []struct {
		name           string
		queryParams    map[string]string
		setupMock     func()
		expectedStatus int
		expectedBody   string
	}{
		{
			name: "list all tasks",
			setupMock: func() {
				mockSvc.On("List", mock.Anything, uint(1), model.TaskFilter{}, model.Pagination{Page: 1, Limit: 10}).
					Return(&model.TaskListResponse{
						Tasks: []*model.Task{
							{
								ID:          1,
								UserID:      1,
								Title:       "Task 1",
								Description: "Desc 1",
								Status:      "todo",
								CreatedAt:   time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
							},
						},
						Total: 1,
					}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `{"status":"OK","data":{"page":0,"tasks":[{"id":1,"user_id":1,"title":"Task 1","description":"Desc 1","status":"todo","created_at":"2023-01-01T00:00:00Z","updated_at":"0001-01-01T00:00:00Z"}],"total":1,"total_page":0}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc.ExpectedCalls = nil
			tt.setupMock()

			req, err := http.NewRequest(http.MethodGet, "/tasks", nil)
			assert.NoError(t, err)

			// Add user ID to context
			ctx := context.WithValue(req.Context(), "userID", uint(1))
			req = req.WithContext(ctx)

			// Add query parameters
			q := req.URL.Query()
			for key, value := range tt.queryParams {
				q.Add(key, value)
			}
			req.URL.RawQuery = q.Encode()

			rr := httptest.NewRecorder()
			handler := http.HandlerFunc(h.ListTasks)

			handler.ServeHTTP(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)
			assert.JSONEq(t, tt.expectedBody, rr.Body.String())

			mockSvc.AssertExpectations(t)
		})
	}
}
