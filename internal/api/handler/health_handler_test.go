package handler_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"tasky-api/internal/api/handler"
)

func TestHealthCheck(t *testing.T) {
	h := handler.NewHealthHandler()
	req, err := http.NewRequest("GET", "/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handlerFunc := http.HandlerFunc(h.HealthCheck)

	handlerFunc.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	expected := `{
		"status": "OK",
		"data": {
			"status": "ok"
		}
	}`
	assert.JSONEq(t, expected, rr.Body.String())
}
