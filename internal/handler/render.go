// Package handler contains HTTP handlers.
// Each handler is a thin layer: parse → service call → respond.
package handler

import (
	"encoding/json"
	"net/http"

	"github.com/rs/zerolog/log"
	"github.com/Arozaa/taskflow-pro/internal/pkg/apperror"
)

// JSON writes a JSON response with the given status code.
func JSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Error().Err(err).Msg("failed to encode response")
	}
}

// Error converts an error to an AppError and writes it as JSON.
func Error(w http.ResponseWriter, err error) {
	appErr := apperror.FromError(err)

	if appErr.HTTPStatus >= 500 {
		log.Error().
			Err(appErr.Err).
			Str("code", string(appErr.Code)).
			Msg("internal error")
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(appErr.HTTPStatus)
	_ = json.NewEncoder(w).Encode(appErr)
}

// Created is a shorthand for 201 Created responses.
func Created(w http.ResponseWriter, data any) {
	JSON(w, http.StatusCreated, data)
}

// NoContent writes a 204 No Content response.
func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

// OK is a shorthand for 200 OK responses.
func OK(w http.ResponseWriter, data any) {
	JSON(w, http.StatusOK, data)
}
