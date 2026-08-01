// Package logger wraps zerolog to provide structured, levelled logging.
// zerolog is chosen because it is the fastest structured logger in Go
// (zero allocations in the hot path) and produces JSON output that
// log aggregation platforms (Datadog, CloudWatch, Loki) can parse natively.
package logger

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// New configures the global zerolog logger and returns it.
// Call this once in main() before any other initialisation.
//
// format: "pretty" outputs human-readable coloured output for local dev.
//         "json"   outputs one JSON object per line for production/containers.
//
// level:  "debug" | "info" | "warn" | "error"
func New(level, format string) zerolog.Logger {
	// --- log level ---
	lvl, err := zerolog.ParseLevel(level)
	if err != nil {
		lvl = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(lvl)

	// --- timestamp format ---
	// Use Unix time for machines, RFC3339 for humans.
	zerolog.TimeFieldFormat = time.RFC3339

	// --- output writer ---
	var writer io.Writer = os.Stdout
	if format == "pretty" {
		// ConsoleWriter adds colour and human-readable formatting.
		// It is NOT safe for production — too slow, non-parseable by machines.
		writer = zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: "15:04:05",
		}
	}

	logger := zerolog.New(writer).
		With().
		Timestamp().            // adds "time" field to every log entry
		Str("service", "taskflow-pro"). // adds static "service" field
		Logger()

	// Replace the global logger so packages that use log.Info() etc. also
	// get the configured instance without needing dependency injection.
	log.Logger = logger

	return logger
}
