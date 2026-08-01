package handler

import (
	"context"
	"net/http"
	"time"

	"gorm.io/gorm"
	"github.com/redis/go-redis/v9"
)

// HealthHandler handles liveness and readiness probes.
// Kubernetes and load balancers use these to determine if the pod is healthy.
type HealthHandler struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewHealthHandler(db *gorm.DB, redis *redis.Client) *HealthHandler {
	return &HealthHandler{db: db, redis: redis}
}

// Liveness returns 200 if the process is running.
// A failing liveness probe causes the container to be restarted.
func (h *HealthHandler) Liveness(w http.ResponseWriter, r *http.Request) {
	OK(w, map[string]string{"status": "ok"})
}

// Readiness returns 200 only if all dependencies are reachable.
// A failing readiness probe removes the pod from the load balancer rotation
// without restarting it — correct for DB/Redis connection issues.
func (h *HealthHandler) Readiness(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	status := map[string]string{
		"status":   "ok",
		"database": "ok",
		"redis":    "ok",
	}
	httpStatus := http.StatusOK

	// Check PostgreSQL
	sqlDB, err := h.db.DB()
	if err != nil || sqlDB.PingContext(ctx) != nil {
		status["database"] = "unavailable"
		status["status"] = "degraded"
		httpStatus = http.StatusServiceUnavailable
	}

	// Check Redis
	if err := h.redis.Ping(ctx).Err(); err != nil {
		status["redis"] = "unavailable"
		status["status"] = "degraded"
		httpStatus = http.StatusServiceUnavailable
	}

	JSON(w, httpStatus, status)
}
