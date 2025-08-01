package errors

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
)

// ErrorResponse represents a standard error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// Predefined error constructors that return Echo HTTPError
func NewValidationError(message string) *echo.HTTPError {
	return echo.NewHTTPError(http.StatusBadRequest, ErrorResponse{
		Error:   "validation_error",
		Message: message,
	})
}

func NewNotFoundError(resource string) *echo.HTTPError {
	return echo.NewHTTPError(http.StatusNotFound, ErrorResponse{
		Error:   "not_found",
		Message: fmt.Sprintf("%s not found", resource),
	})
}

func NewInternalError(message string) *echo.HTTPError {
	return echo.NewHTTPError(http.StatusInternalServerError, ErrorResponse{
		Error:   "internal_error",
		Message: message,
	})
}

func NewMethodNotAllowedError() *echo.HTTPError {
	return echo.NewHTTPError(http.StatusMethodNotAllowed, ErrorResponse{
		Error:   "method_not_allowed",
		Message: "Method not allowed",
	})
}

func NewBadRequestError(message string) *echo.HTTPError {
	return echo.NewHTTPError(http.StatusBadRequest, ErrorResponse{
		Error:   "bad_request",
		Message: message,
	})
}

func NewUnauthorizedError(message string) *echo.HTTPError {
	return echo.NewHTTPError(http.StatusUnauthorized, ErrorResponse{
		Error:   "unauthorized",
		Message: message,
	})
}

func NewConflictError(message string) *echo.HTTPError {
	return echo.NewHTTPError(http.StatusConflict, ErrorResponse{
		Error:   "conflict",
		Message: message,
	})
}

// CustomHTTPErrorHandler leverages Echo's error handling
func CustomHTTPErrorHandler(err error, c echo.Context) {
	// Don't send response if already committed
	if c.Response().Committed {
		return
	}

	var response ErrorResponse
	var code int

	if he, ok := err.(*echo.HTTPError); ok {
		code = he.Code
		
		// Check if the message is already our ErrorResponse format
		if errResp, ok := he.Message.(ErrorResponse); ok {
			response = errResp
		} else {
			// Convert Echo's default error to our format
			response = ErrorResponse{
				Error:   getErrorType(he.Code),
				Message: fmt.Sprintf("%v", he.Message),
			}
		}
	} else {
		// Handle unexpected errors
		code = http.StatusInternalServerError
		response = ErrorResponse{
			Error:   "internal_error",
			Message: "An unexpected error occurred",
		}
	}

	// Log the error (Echo's logger)
	c.Logger().Error(err)

	// Send JSON error response
	c.JSON(code, response)
}

// Helper function to map HTTP status codes to error types
func getErrorType(code int) string {
	switch code {
	case http.StatusBadRequest:
		return "bad_request"
	case http.StatusUnauthorized:
		return "unauthorized"
	case http.StatusForbidden:
		return "forbidden"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusMethodNotAllowed:
		return "method_not_allowed"
	case http.StatusConflict:
		return "conflict"
	case http.StatusUnprocessableEntity:
		return "validation_error"
	case http.StatusInternalServerError:
		return "internal_error"
	default:
		return "error"
	}
}