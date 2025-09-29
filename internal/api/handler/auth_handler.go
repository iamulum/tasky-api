package handler

import (
	"encoding/json"
	"net/http"

	"tasky-api/internal/api/response"
	"tasky-api/internal/api/validator"
	"tasky-api/internal/model"
	"tasky-api/internal/service"

	"github.com/go-chi/chi/v5"
)

type AuthHandler struct {
	authService service.AuthService
}

// NewAuthHandler creates a new authentication handler
func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// RegisterRoutes registers authentication routes
func (h *AuthHandler) RegisterRoutes(r chi.Router) {
	r.Post("/register", h.Register)
	r.Post("/login", h.Login)
}

// Register handles user registration
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate request
	if errs := validator.Validate(req); len(errs) > 0 {
		response.ValidationError(w, errs)
		return
	}

	user, err := h.authService.Register(req.Email, req.Password)
	if err != nil {
		status := http.StatusInternalServerError
		if err == service.ErrEmailAlreadyExists {
			status = http.StatusConflict
		}
		response.Error(w, status, err.Error())
		return
	}

	response.JSON(w, http.StatusCreated, user)
}

// Login handles user login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate request
	if errs := validator.Validate(req); len(errs) > 0 {
		response.ValidationError(w, errs)
		return
	}

	token, err := h.authService.Login(req.Email, req.Password)
	if err != nil {
		status := http.StatusInternalServerError
		if err == service.ErrInvalidCredentials {
			status = http.StatusUnauthorized
		}
		response.Error(w, status, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{
		"token": token,
	})
}

// decodeJSON is a helper function to decode JSON request body
func decodeJSON(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}
