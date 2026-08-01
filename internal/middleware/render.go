package middleware

import (
	"encoding/json"
	"net/http"

	"github.com/Arozaa/taskflow-pro/internal/pkg/apperror"
	"github.com/rs/zerolog/log"
)

// renderError writes an AppError as a JSON response.
// This is a package-level helper shared across all middleware.
// Handlers use their own render helpers (in handler package).
func renderError(w http.ResponseWriter, appErr *apperror.AppError) {
	// Log 500s with full error details (internal errors only — never to client)
	if appErr.HTTPStatus >= 500 {
		log.Error().
			Err(appErr.Err).
			Str("code", string(appErr.Code)).
			Msg("internal server error")
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(appErr.HTTPStatus)
	_ = json.NewEncoder(w).Encode(appErr)
}
