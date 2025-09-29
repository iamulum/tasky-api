package service

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"tasky-api/internal/model"
	"tasky-api/internal/repository"
)

// MockUserRepository is a mock implementation of the UserRepository interface
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(user *model.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) FindByEmail(email string) (*model.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) FindByID(id uint) (*model.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func TestAuthService_Login(t *testing.T) {
	tests := []struct {
		name        string
		email       string
		password    string
		setupMock   func(*MockUserRepository)
		expectedErr error
	}{
		{
			name:     "successful login",
			email:    "test@example.com",
			password: "password123",
			setupMock: func(mockRepo *MockUserRepository) {
				hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
				mockRepo.On("FindByEmail", "test@example.com").Return(&model.User{
					ID:       1,
					Email:    "test@example.com",
					Password: string(hashedPassword),
				}, nil)
			},
			expectedErr: nil,
		},
		{
			name:     "user not found",
			email:    "nonexistent@example.com",
			password: "password123",
			setupMock: func(mockRepo *MockUserRepository) {
				mockRepo.On("FindByEmail", "nonexistent@example.com").Return(nil, repository.ErrNotFound)
			},
			expectedErr: ErrInvalidCredentials,
		},
		{
			name:     "invalid password",
			email:    "test@example.com",
			password: "wrongpassword",
			setupMock: func(mockRepo *MockUserRepository) {
				mockRepo.On("FindByEmail", "test@example.com").Return(&model.User{
					ID:       1,
					Email:    "test@example.com",
					Password: "$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi", // hash of "password123"
				}, nil)
			},
			expectedErr: ErrInvalidCredentials,
		},
	}

	jwtSecret := "test_secret"

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserRepository)
			if tt.setupMock != nil {
				tt.setupMock(mockRepo)
			}

			svc := NewAuthService(jwtSecret, mockRepo)

			token, err := svc.Login(tt.email, tt.password)
			if tt.expectedErr != nil {
				assert.ErrorIs(t, err, tt.expectedErr)
				assert.Empty(t, token)
			} else {
				require.NoError(t, err)
				assert.NotEmpty(t, token)

				// Verify the token can be parsed
				parsed, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
					return []byte(jwtSecret), nil
				})
				require.NoError(t, err)
				assert.True(t, parsed.Valid)

				// Verify claims
				claims, ok := parsed.Claims.(jwt.MapClaims)
				require.True(t, ok)
				assert.Equal(t, float64(1), claims["user_id"].(float64))
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestAuthService_ParseToken(t *testing.T) {
	tests := []struct {
		name        string
		userID      uint
		tokenString string
		setupMock   func(*MockUserRepository)
		expectedErr bool
	}{
		{
			name:   "valid token",
			userID: 1,
			setupMock: func(mockRepo *MockUserRepository) {
				mockRepo.On("FindByID", uint(1)).Return(&model.User{ID: 1}, nil).Once()
			},
			tokenString: generateTestToken(t, 1, "test_secret", time.Hour),
			expectedErr: false,
		},
		{
			name:        "expired token",
			userID:      1,
			tokenString: generateTestToken(t, 1, "test_secret", -time.Hour),
			expectedErr: true,
		},
		{
			name:        "invalid signature",
			userID:      1,
			tokenString: generateTestToken(t, 1, "wrong_secret", time.Hour),
			expectedErr: true,
		},
		{
			name:        "malformed token",
			tokenString: "malformed.token.here",
			expectedErr: true,
		},
		{
			name:   "user not found",
			userID: 999,
			setupMock: func(mockRepo *MockUserRepository) {
				mockRepo.On("FindByID", uint(999)).Return(nil, repository.ErrNotFound).Once()
			},
			tokenString: generateTestToken(t, 999, "test_secret", time.Hour),
			expectedErr: true,
		},
	}

	jwtSecret := "test_secret"

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserRepository)
			if tt.setupMock != nil {
				tt.setupMock(mockRepo)
			}

			svc := NewAuthService(jwtSecret, mockRepo)

			userID, err := svc.ParseToken(tt.tokenString)
			if tt.expectedErr {
				assert.Error(t, err)
				assert.Zero(t, userID)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.userID, userID)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func generateTestToken(t *testing.T, userID uint, secret string, expiresIn time.Duration) string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(expiresIn).Unix(),
	})

	tokenString, err := token.SignedString([]byte(secret))
	require.NoError(t, err)

	return tokenString
}
