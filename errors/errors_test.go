package errors

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestErrorConstructors(t *testing.T) {
	tests := []struct {
		name     string
		fn       func() *echo.HTTPError
		wantCode int
		wantType string
	}{
		{
			name:     "NewValidationError",
			fn:       func() *echo.HTTPError { return NewValidationError("test validation error") },
			wantCode: http.StatusBadRequest,
			wantType: "validation_error",
		},
		{
			name:     "NewNotFoundError",
			fn:       func() *echo.HTTPError { return NewNotFoundError("Task") },
			wantCode: http.StatusNotFound,
			wantType: "not_found",
		},
		{
			name:     "NewInternalError",
			fn:       func() *echo.HTTPError { return NewInternalError("test internal error") },
			wantCode: http.StatusInternalServerError,
			wantType: "internal_error",
		},
		{
			name:     "NewBadRequestError",
			fn:       func() *echo.HTTPError { return NewBadRequestError("test bad request") },
			wantCode: http.StatusBadRequest,
			wantType: "bad_request",
		},
		{
			name:     "NewUnauthorizedError",
			fn:       func() *echo.HTTPError { return NewUnauthorizedError("test unauthorized") },
			wantCode: http.StatusUnauthorized,
			wantType: "unauthorized",
		},
		{
			name:     "NewConflictError",
			fn:       func() *echo.HTTPError { return NewConflictError("test conflict") },
			wantCode: http.StatusConflict,
			wantType: "conflict",
		},
		{
			name:     "NewMethodNotAllowedError",
			fn:       func() *echo.HTTPError { return NewMethodNotAllowedError() },
			wantCode: http.StatusMethodNotAllowed,
			wantType: "method_not_allowed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.fn()
			
			if err.Code != tt.wantCode {
				t.Errorf("Expected code %d, got %d", tt.wantCode, err.Code)
			}
			
			errResp, ok := err.Message.(ErrorResponse)
			if !ok {
				t.Errorf("Expected ErrorResponse, got %T", err.Message)
				return
			}
			
			if errResp.Error != tt.wantType {
				t.Errorf("Expected error type %s, got %s", tt.wantType, errResp.Error)
			}
		})
	}
}

func TestCustomHTTPErrorHandler(t *testing.T) {
	e := echo.New()
	
	tests := []struct {
		name           string
		err            error
		expectedCode   int
		expectedType   string
	}{
		{
			name:         "Custom ErrorResponse",
			err:          NewNotFoundError("Task"),
			expectedCode: http.StatusNotFound,
			expectedType: "not_found",
		},
		{
			name:         "Echo HTTP Error",
			err:          echo.NewHTTPError(http.StatusBadRequest, "bad request"),
			expectedCode: http.StatusBadRequest,
			expectedType: "bad_request",
		},
		{
			name:         "Generic Error",
			err:          echo.NewHTTPError(http.StatusInternalServerError, "something went wrong"),
			expectedCode: http.StatusInternalServerError,
			expectedType: "internal_error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			CustomHTTPErrorHandler(tt.err, c)

			if rec.Code != tt.expectedCode {
				t.Errorf("Expected status code %d, got %d", tt.expectedCode, rec.Code)
			}

			var response ErrorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Errorf("Could not unmarshal response: %v", err)
			}

			if response.Error != tt.expectedType {
				t.Errorf("Expected error type %s, got %s", tt.expectedType, response.Error)
			}
		})
	}
}

func TestGetErrorType(t *testing.T) {
	tests := []struct {
		code     int
		expected string
	}{
		{http.StatusBadRequest, "bad_request"},
		{http.StatusUnauthorized, "unauthorized"},
		{http.StatusForbidden, "forbidden"},
		{http.StatusNotFound, "not_found"},
		{http.StatusMethodNotAllowed, "method_not_allowed"},
		{http.StatusConflict, "conflict"},
		{http.StatusUnprocessableEntity, "validation_error"},
		{http.StatusInternalServerError, "internal_error"},
		{999, "error"}, // Unknown status code
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := getErrorType(tt.code)
			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}