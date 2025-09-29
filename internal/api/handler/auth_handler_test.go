package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"tasky-api/internal/api/handler"
	"tasky-api/internal/model"
	"tasky-api/internal/service"
)

type mockAuthService struct {
	mock.Mock
}

func (m *mockAuthService) Register(email, password string) (*model.User, error) {
	args := m.Called(email, password)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *mockAuthService) Login(email, password string) (string, error) {
	args := m.Called(email, password)
	return args.String(0), args.Error(1)
}

func (m *mockAuthService) ParseToken(tokenString string) (uint, error) {
	args := m.Called(tokenString)
	return args.Get(0).(uint), args.Error(1)
}

func TestAuthHandler_Register(t *testing.T) {
	mockSvc := new(mockAuthService)
	h := handler.NewAuthHandler(mockSvc)
	tests := []struct {
		name           string
		request        model.RegisterRequest
		setupMock     func()
		expectedStatus int
		expectedBody   string
	}{
		{
			name: "successful registration",
			request: model.RegisterRequest{
				Email:    "test@example.com",
				Password: "password123",
			},
			setupMock: func() {
				mockSvc.On("Register", "test@example.com", "password123").
					Return(&model.User{ID: 1, Email: "test@example.com"}, nil)
			},
			expectedStatus: http.StatusCreated,
			expectedBody:   `{"status":"Created","data":{"id":1,"email":"test@example.com","created_at":"0001-01-01T00:00:00Z","updated_at":"0001-01-01T00:00:00Z"}}`,
		},
		{
			name: "duplicate email",
			request: model.RegisterRequest{
				Email:    "duplicate@example.com",
				Password: "password123",
			},
			setupMock: func() {
				mockSvc.On("Register", "duplicate@example.com", "password123").
					Return((*model.User)(nil), service.ErrEmailAlreadyExists)
			},
			expectedStatus: http.StatusConflict,
			expectedBody:   `{"status":"Conflict","message":"email already exists"}`,
		},
		{
			name: "invalid email format",
			request: model.RegisterRequest{
				Email:    "invalid-email",
				Password: "password123",
			},
			setupMock:     func() {},
			expectedStatus: http.StatusUnprocessableEntity,
			expectedBody:   `{"status":"Unprocessable Entity","message":"Validation failed","errors":{"Email":"email"}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc.ExpectedCalls = nil
			tt.setupMock()

			// Create request body
			body, err := json.Marshal(tt.request)
			assert.NoError(t, err)

			req, err := http.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(body))
			assert.NoError(t, err)

			rr := httptest.NewRecorder()
			handler := http.HandlerFunc(h.Register)

			handler.ServeHTTP(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)
			assert.JSONEq(t, tt.expectedBody, rr.Body.String())

			mockSvc.AssertExpectations(t)
		})
	}
}

func TestAuthHandler_Login(t *testing.T) {
	mockSvc := new(mockAuthService)
	h := handler.NewAuthHandler(mockSvc)

	tests := []struct {
		name           string
		request        model.LoginRequest
		setupMock     func()
		expectedStatus int
		expectedBody   string
	}{
		{
			name: "successful login",
			request: model.LoginRequest{
				Email:    "test@example.com",
				Password: "password123",
			},
			setupMock: func() {
				mockSvc.On("Login", "test@example.com", "password123").
					Return("test.token.123", nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `{"status":"OK","data":{"token":"test.token.123"}}`,
		},
		{
			name: "invalid credentials",
			request: model.LoginRequest{
				Email:    "test@example.com",
				Password: "wrongpassword",
			},
			setupMock: func() {
				mockSvc.On("Login", "test@example.com", "wrongpassword").
					Return("", service.ErrInvalidCredentials)
			},
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   `{"status":"Unauthorized","message":"invalid email or password"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc.ExpectedCalls = nil
			tt.setupMock()

			// Create request body
			body, err := json.Marshal(tt.request)
			assert.NoError(t, err)

			req, err := http.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(body))
			assert.NoError(t, err)

			rr := httptest.NewRecorder()
			handler := http.HandlerFunc(h.Login)

			handler.ServeHTTP(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)
			assert.JSONEq(t, tt.expectedBody, rr.Body.String())

			mockSvc.AssertExpectations(t)
		})
	}
}
