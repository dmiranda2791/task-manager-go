package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"task-manager-go/utils"
)

func TestHealthHandler_GET(t *testing.T) {
	// Setup Echo
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	// Call our handler function
	if err := HealthHandler(c); err != nil {
		t.Errorf("HealthHandler returned an error: %v", err)
	}

	// Check the status code
	if rec.Code != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", rec.Code, http.StatusOK)
	}

	// Check the response header
	expected := "application/json"
	if contentType := rec.Header().Get("Content-Type"); contentType != expected {
		t.Errorf("handler returned wrong content type: got %v want %v", contentType, expected)
	}

	// Check the response body
	var response utils.HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Errorf("Could not unmarshal response: %v", err)
	}

	// Check the status field
	if response.Status != "ok" {
		t.Errorf("Expected status 'ok', got %v", response.Status)
	}

	// Check that timestamp is a valid RFC3339 format
	if _, err := time.Parse(time.RFC3339, response.Timestamp); err != nil {
		t.Errorf("Timestamp is not in RFC3339 format: %v", err)
	}

	// Check that timestamp is recent (within last 5 seconds)
	parsedTime, _ := time.Parse(time.RFC3339, response.Timestamp)
	if time.Since(parsedTime) > 5*time.Second {
		t.Errorf("Timestamp is not recent: %v", response.Timestamp)
	}
}