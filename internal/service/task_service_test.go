package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"tasky-api/internal/model"
	"tasky-api/internal/repository"
)

type mockTaskRepository struct {
	mock.Mock
}

func (m *mockTaskRepository) Create(ctx context.Context, task *model.Task) error {
	args := m.Called(ctx, task)
	return args.Error(0)
}

func (m *mockTaskRepository) FindByID(ctx context.Context, id uint) (*model.Task, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Task), args.Error(1)
}

func (m *mockTaskRepository) FindByUserID(ctx context.Context, userID uint, filter model.TaskFilter, pagination model.Pagination) ([]*model.Task, int64, error) {
	args := m.Called(ctx, userID, filter, pagination)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*model.Task), args.Get(1).(int64), args.Error(2)
}

func (m *mockTaskRepository) Update(ctx context.Context, task *model.Task) error {
	args := m.Called(ctx, task)
	return args.Error(0)
}

func (m *mockTaskRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *mockTaskRepository) BulkUpdateStatus(ctx context.Context, userID uint, ids []uint, status model.TaskStatus) (int64, error) {
	args := m.Called(ctx, userID, ids, status)
	return args.Get(0).(int64), args.Error(1)
}

func TestTaskService_List(t *testing.T) {
	tests := []struct {
		name    string
		userID  uint
		filter  model.TaskFilter
		setup   func(*mockTaskRepository)
		want    []*model.Task
		wantErr bool
	}{
		{
			name:   "list tasks",
			userID: 1,
			filter: model.TaskFilter{
				Status: stringPtr("todo"),
			},
			setup: func(m *mockTaskRepository) {
				m.On("FindByUserID", mock.Anything, uint(1), model.TaskFilter{
					Status: stringPtr("todo"),
				}, model.Pagination{Page: 1, Limit: 10}).
					Return([]*model.Task{
						{
							ID:     1,
							UserID: 1,
							Title:  "Test Task 1",
						},
					}, int64(1), nil)
			},
			want: []*model.Task{
				{
					ID:     1,
					UserID: 1,
					Title:  "Test Task 1",
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(mockTaskRepository)
			if tt.setup != nil {
				tt.setup(repo)
			}

			svc := NewTaskService(repo)

			resp, err := svc.List(context.Background(), tt.userID, tt.filter, model.Pagination{Page: 1, Limit: 10})
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, resp.Tasks)
				assert.Equal(t, 1, resp.Total)
			}

			repo.AssertExpectations(t)
		})
	}
}

func stringPtr(s string) *string {
	return &s
}

func TestTaskService_Get(t *testing.T) {
	tests := []struct {
		name    string
		taskID  uint
		userID  uint
		setup   func(*mockTaskRepository)
		want    *model.Task
		wantErr bool
	}{
		{
			name:   "task found",
			taskID: 1,
			userID: 1,
			setup: func(m *mockTaskRepository) {
				m.On("FindByID", mock.Anything, uint(1)).
					Return(&model.Task{
						ID:     1,
						UserID: 1,
						Title:  "Test Task",
					}, nil)
			},
			want: &model.Task{
				ID:     1,
				UserID: 1,
				Title:  "Test Task",
			},
			wantErr: false,
		},
		{
			name:   "task not found",
			taskID: 2,
			userID: 1,
			setup: func(m *mockTaskRepository) {
				m.On("FindByID", mock.Anything, uint(2)).
					Return(nil, repository.ErrNotFound)
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(mockTaskRepository)
			if tt.setup != nil {
				tt.setup(repo)
			}

			svc := NewTaskService(repo)

			got, err := svc.Get(context.Background(), tt.taskID, tt.userID)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}

			repo.AssertExpectations(t)
		})
	}
}

