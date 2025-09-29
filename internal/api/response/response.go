package response

import (
	"encoding/json"
	"log"
	"net/http"
)

// JSON writes a JSON response with the given status code and data
func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if data == nil {
		data = struct{}{}
	}

	resp := struct {
		Status  string      `json:"status"`
		Data    interface{} `json:"data,omitempty"`
		Message string      `json:"message,omitempty"`
	}{
		Status: http.StatusText(status),
		Data:   data,
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
	}
}

// Error writes an error response with the given status code and message
func Error(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	errResp := struct {
		Status  string `json:"status"`
		Message string `json:"message"`
	}{
		Status:  http.StatusText(status),
		Message: message,
	}

	if err := json.NewEncoder(w).Encode(errResp); err != nil {
		log.Printf("Error encoding error response: %v", err)
	}
}

// ValidationError writes a validation error response
func ValidationError(w http.ResponseWriter, errors map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnprocessableEntity)

	errResp := struct {
		Status  string            `json:"status"`
		Message string            `json:"message"`
		Errors  map[string]string `json:"errors,omitempty"`
	}{
		Status:  http.StatusText(http.StatusUnprocessableEntity),
		Message: "Validation failed",
		Errors:  errors,
	}

	if err := json.NewEncoder(w).Encode(errResp); err != nil {
		log.Printf("Error encoding validation error response: %v", err)
	}
}
