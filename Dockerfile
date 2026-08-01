# Multi-stage build — produces a minimal production image (~15MB).
#
# Stage 1 (builder): Full Go toolchain, compiles the binary.
# Stage 2 (final):   Distroless base, just the binary + certs.
#
# Why multi-stage?
# The Go build toolchain is ~600MB. We don't need it in production.
# Smaller images = faster deploys, smaller attack surface, less bandwidth.

# ── Stage 1: Build ───────────────────────────────────────────────────────────
FROM golang:1.24-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

# Copy go.mod and go.sum FIRST, then download dependencies.
# Docker layer caching: if these files don't change, the next RUN
# layer is cached and dependencies aren't re-downloaded on every build.
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code
COPY . .

# Build the binary.
# CGO_ENABLED=0 produces a statically linked binary (no shared library deps).
# -ldflags="-s -w" strips debug symbols to reduce binary size.
# -trimpath removes absolute file paths from the binary (security best practice).
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build \
    -ldflags="-s -w" \
    -trimpath \
    -o /app/taskflow \
    ./cmd/api

# ── Stage 2: Runtime ─────────────────────────────────────────────────────────
# Use a minimal Alpine image (not scratch) so we can run shell commands for debugging.
# In prod, consider gcr.io/distroless/static-debian12 for zero shell attack surface.
FROM alpine:3.20

# Install runtime CA certificates (needed for HTTPS calls to external services)
# and timezone data (needed for correct time handling).
RUN apk add --no-cache ca-certificates tzdata

# Create a non-root user. Running as root in a container is a security risk.
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

# Copy only the compiled binary from the builder stage
COPY --from=builder /app/taskflow .

# Switch to non-root user
USER appuser

# Document the port (doesn't actually publish — that's docker run / compose)
EXPOSE 8080

# Healthcheck for Docker's built-in health monitoring
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget -qO- http://localhost:8080/health || exit 1

# Run the binary
ENTRYPOINT ["/app/taskflow"]
