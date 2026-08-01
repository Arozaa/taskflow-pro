// Package server sets up and manages the HTTP server lifecycle.
package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog/log"
)

// Server wraps net/http.Server with graceful shutdown logic.
type Server struct {
	httpServer *http.Server
}

// New creates a configured HTTP server.
func New(handler http.Handler, port string) *Server {
	return &Server{
		httpServer: &http.Server{
			Addr:    fmt.Sprintf(":%s", port),
			Handler: handler,

			// Timeouts prevent slow/malicious clients from holding connections open.
			ReadTimeout:       15 * time.Second,
			WriteTimeout:      15 * time.Second,
			IdleTimeout:       60 * time.Second,
			ReadHeaderTimeout: 5 * time.Second,

			// Limit maximum header size to prevent header flooding.
			MaxHeaderBytes: 1 << 20, // 1 MB
		},
	}
}

// Start begins listening and blocks until a shutdown signal is received.
// On SIGTERM or SIGINT, it initiates a graceful shutdown with a 30s timeout.
//
// Why 30 seconds?
// Kubernetes sends SIGTERM then waits 30 seconds (terminationGracePeriodSeconds)
// before sending SIGKILL. We match this to ensure in-flight requests can complete.
func (s *Server) Start() error {
	// Channel to receive OS signals.
	// Buffer of 1 so the signal sender isn't blocked if we're slow to receive.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	// Start the server in a goroutine so we can listen for signals concurrently.
	serverErr := make(chan error, 1)
	go func() {
		log.Info().Str("addr", s.httpServer.Addr).Msg("server starting")
		if err := s.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	// Block until we receive a signal OR a fatal server error.
	select {
	case err := <-serverErr:
		return fmt.Errorf("server error: %w", err)

	case sig := <-quit:
		log.Info().Str("signal", sig.String()).Msg("shutdown signal received, gracefully shutting down...")

		// Give in-flight requests up to 30 seconds to complete.
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := s.httpServer.Shutdown(ctx); err != nil {
			return fmt.Errorf("graceful shutdown failed: %w", err)
		}

		log.Info().Msg("server stopped gracefully")
		return nil
	}
}
