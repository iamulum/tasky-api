package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"tasky-api/internal/model"
	"tasky-api/internal/repository"
)

var (
	// ErrInvalidCredentials is returned when the provided credentials are invalid
	ErrInvalidCredentials = errors.New("invalid email or password")
	// ErrEmailAlreadyExists is returned when trying to register with an existing email
	ErrEmailAlreadyExists = errors.New("email already exists")
)

// AuthService defines the interface for authentication operations
type AuthService interface {
	// Register creates a new user account
	Register(email, password string) (*model.User, error)

	// Login authenticates a user and returns a JWT token
	Login(email, password string) (string, error)

	// ParseToken parses and validates a JWT token
	ParseToken(tokenString string) (uint, error)
}

type authService struct {
	jwtSecret     []byte
	userRepo      repository.UserRepository
	tokenDuration time.Duration
}

// NewAuthService creates a new authentication service
func NewAuthService(jwtSecret string, userRepo repository.UserRepository) AuthService {
	return &authService{
		jwtSecret:     []byte(jwtSecret),
		userRepo:      userRepo,
		tokenDuration: 24 * time.Hour,
	}
}

func (s *authService) Register(email, password string) (*model.User, error) {
	// Check if user already exists
	existingUser, err := s.userRepo.FindByEmail(email)
	if err == nil && existingUser != nil {
		return nil, ErrEmailAlreadyExists
	}

	// Hash the password
	hashedPassword, err := hashPassword(password)
	if err != nil {
		return nil, err
	}

	// Create new user
	user := &model.User{
		Email:    email,
		Password: hashedPassword,
	}

	// Save to database
	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	// Clear the password before returning
	user.Password = ""
	return user, nil
}

func (s *authService) Login(email, password string) (string, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		if err == repository.ErrNotFound {
			return "", ErrInvalidCredentials
		}
		return "", err
	}

	// Verify password
	if err := checkPassword(password, user.Password); err != nil {
		return "", ErrInvalidCredentials
	}

	// Create a new token object, specifying signing method and the claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(s.tokenDuration).Unix(),
	})

	// Sign and get the complete encoded token as a string
	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (s *authService) ParseToken(tokenString string) (uint, error) {
	// Parse the token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Validate the alg is what you expect:
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}

		return s.jwtSecret, nil
	})

	if err != nil {
		return 0, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		// Extract the user ID from the token
		userID, ok := claims["user_id"].(float64)
		if !ok {
			return 0, errors.New("invalid token: user_id claim missing or invalid")
		}

		// Verify user exists
		user, err := s.userRepo.FindByID(uint(userID))
		if err != nil {
			return 0, errors.New("user not found")
		}

		return user.ID, nil
	}

	return 0, errors.New("invalid token")
}

// hashPassword hashes a password using bcrypt
func hashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

// checkPassword checks if the provided password matches the hashed password
func checkPassword(password, hashedPassword string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

// SetTokenDuration sets the token expiration duration
func (s *authService) SetTokenDuration(duration time.Duration) {
	s.tokenDuration = duration
}
