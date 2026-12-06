package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/xinlonghe2512/codec-lens/internal/server"
)

// HealthHandler handles application health checks.
type HealthHandler struct {
	Handler
}

// NewHealthHandler creates a new health handler.
func NewHealthHandler(s *server.Server) *HealthHandler {
	return &HealthHandler{
		Handler: NewHandler(s),
	}
}

// Health checks whether the application is running.
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().UTC(),
	})
}

// Ready checks whether the application is ready to serve requests.
func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	checks := make(map[string]interface{})
	isReady := true

	// Check database connectivity.
	if h.server.Database == nil {
		checks["database"] = map[string]interface{}{
			"status": "unhealthy",
			"error":  "database is not initialized",
		}
		isReady = false
	} else {
		start := time.Now()

		if err := h.server.Database.PingContext(ctx); err != nil {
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
		h.server.Logger.Error(
			"failed to encode health check response",
			"error", err,
		)
	}
}
