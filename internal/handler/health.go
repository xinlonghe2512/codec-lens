package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/xinlonghe2512/codec-lens/internal/logger"
)

// HealthHandler handles application health checks.
type HealthHandler struct {
	database *sql.DB
	logger   *logger.Logger
}

// NewHealthHandler creates a new health handler.
func NewHealthHandler(
	database *sql.DB,
	logger *logger.Logger,
) *HealthHandler {
	return &HealthHandler{
		database: database,
		logger:   logger,
	}
}

// Health checks whether the application is running.
func (h *HealthHandler) HealthCheck(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().UTC(),
	})
}

// Ready checks whether the application is ready to serve requests.
func (h *HealthHandler) Ready(
	w http.ResponseWriter,
	r *http.Request,
) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	checks := make(map[string]interface{})
	isReady := true

	// Check database connectivity.
	if h.database == nil {
		checks["database"] = map[string]interface{}{
			"status": "unhealthy",
			"error":  "database is not initialized",
		}
		isReady = false
	} else {
		start := time.Now()

		if err := h.database.PingContext(ctx); err != nil {
			checks["database"] = map[string]interface{}{
				"status":        "unhealthy",
				"response_time": time.Since(start).String(),
			}
			isReady = false
		} else {
			checks["database"] = map[string]interface{}{
				"status":        "healthy",
				"response_time": time.Since(start).String(),
			}
		}
	}

	status := http.StatusOK
	healthStatus := "healthy"

	if !isReady {
		status = http.StatusServiceUnavailable
		healthStatus = "unhealthy"
	}

	h.writeJSON(w, status, map[string]interface{}{
		"status":    healthStatus,
		"timestamp": time.Now().UTC(),
		"checks":    checks,
	})
}

// writeJSON writes a JSON HTTP response.
func (h *HealthHandler) writeJSON(
	w http.ResponseWriter,
	status int,
	data interface{},
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error(
			"failed to encode health check response",
			"error", err,
		)
	}
}
