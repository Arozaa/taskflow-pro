// Package apperror defines typed application errors.
// The key design principle: errors carry their own HTTP status code.
// This means handlers never contain status-code logic — they just
// call apperror.Render(w, err) and the error knows what to send.
package apperror

import (
	"errors"
	"net/http"
)

// Code is a machine-readable error identifier.
// Clients can switch on this in their error handling logic.
type Code string

const (
	CodeBadRequest          Code = "BAD_REQUEST"
	CodeUnauthorized        Code = "UNAUTHORIZED"
	CodeForbidden           Code = "FORBIDDEN"
	CodeNotFound            Code = "NOT_FOUND"
	CodeConflict            Code = "CONFLICT"
	CodeUnprocessable       Code = "UNPROCESSABLE_ENTITY"
	CodeTooManyRequests     Code = "TOO_MANY_REQUESTS"
	CodeInternalServerError Code = "INTERNAL_SERVER_ERROR"
)

// AppError is our standard error type. It implements the error interface
// so it can be used anywhere a plain error is expected.
type AppError struct {
	// HTTPStatus is the HTTP status code to return to the client.
	HTTPStatus int `json:"-"`

	// Code is a stable, machine-readable string identifier.
	Code Code `json:"code"`

	// Message is a human-readable explanation for the client.
	Message string `json:"message"`

	// Details carries field-level validation errors when Code == CodeUnprocessable.
	Details any `json:"details,omitempty"`

	// Err is the underlying wrapped error for internal logging.
	// It is never sent to the client.
	Err error `json:"-"`
}

// Error implements the error interface.
func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

// Unwrap allows errors.Is / errors.As to traverse the error chain.
func (e *AppError) Unwrap() error {
	return e.Err
}

// -------------------------
// Constructor helpers
// -------------------------

func New(status int, code Code, message string, err error) *AppError {
	return &AppError{
		HTTPStatus: status,
		Code:       code,
		Message:    message,
		Err:        err,
	}
}

func BadRequest(message string, err error) *AppError {
	return New(http.StatusBadRequest, CodeBadRequest, message, err)
}

func Unauthorized(message string) *AppError {
	return New(http.StatusUnauthorized, CodeUnauthorized, message, nil)
}

func Forbidden(message string) *AppError {
	return New(http.StatusForbidden, CodeForbidden, message, nil)
}

func NotFound(resource string) *AppError {
	return New(http.StatusNotFound, CodeNotFound, resource+" not found", nil)
}

func Conflict(message string) *AppError {
	return New(http.StatusConflict, CodeConflict, message, nil)
}

func Unprocessable(message string, details any) *AppError {
	return &AppError{
		HTTPStatus: http.StatusUnprocessableEntity,
		Code:       CodeUnprocessable,
		Message:    message,
		Details:    details,
	}
}

func TooManyRequests() *AppError {
	return New(http.StatusTooManyRequests, CodeTooManyRequests, "rate limit exceeded", nil)
}

func Internal(err error) *AppError {
	return New(http.StatusInternalServerError, CodeInternalServerError, "an internal error occurred", err)
}

// -------------------------
// Type assertion helper
// -------------------------

// FromError attempts to cast err to *AppError.
// If it's not an AppError, it wraps it as a 500.
func FromError(err error) *AppError {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return Internal(err)
}
