package utils

import (
	"fmt"
	"net/http"
)

// AppError represents a structured domain or HTTP error handled by the global error middleware.
type AppError struct {
	StatusCode int
	Message    string
	Details    any
}

// Error implements the error interface.
func (e *AppError) Error() string {
	if e.Details != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Details)
	}
	return e.Message
}

// NewAppError creates a new AppError instance.
func NewAppError(statusCode int, message string, details any) *AppError {
	return &AppError{
		StatusCode: statusCode,
		Message:    message,
		Details:    details,
	}
}

// ErrBadRequest creates a 400 Bad Request AppError.
func ErrBadRequest(message string, details any) *AppError {
	return NewAppError(http.StatusBadRequest, message, details)
}

// ErrNotFound creates a 404 Not Found AppError.
func ErrNotFound(message string) *AppError {
	return NewAppError(http.StatusNotFound, message, nil)
}

// ErrConflict creates a 409 Conflict AppError.
func ErrConflict(message string) *AppError {
	return NewAppError(http.StatusConflict, message, nil)
}

// ErrInternal creates a 500 Internal Server Error AppError.
func ErrInternal(message string) *AppError {
	return NewAppError(http.StatusInternalServerError, message, nil)
}
