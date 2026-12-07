package handler

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/xinlonghe2512/codec-lens/internal/logger"
	"github.com/xinlonghe2512/codec-lens/internal/util/json"
)

type HealthHandler struct {
	database *sql.DB
	logger   *logger.Logger
}

func NewHealthHandler(
	database *sql.DB,
	logger *logger.Logger,
) *HealthHandler {
	return &HealthHandler{
		database: database,
		logger:   logger,
	}
}

type HealthResponse struct {
	Status    string    `json:"status" example:"healthy"`
	Timestamp time.Time `json:"timestamp"`
}

type HealthCheckDetail struct {
	Status       string `json:"status" example:"healthy"`
	ResponseTime string `json:"response_time,omitempty" example:"2ms"`
	Error        string `json:"error,omitempty" example:"database is not initialized"`
}

type ReadinessResponse struct {
	Status    string                       `json:"status" example:"healthy"`
	Timestamp time.Time                    `json:"timestamp"`
	Checks    map[string]HealthCheckDetail `json:"checks"`
}

// HealthCheck godoc
// @Summary Liveness check
// @Description Checks whether the application process is running.
// @Tags Health
// @Produce json
// @Success 200 {object} HealthResponse
// @Router /health [get]
func (h *HealthHandler) HealthCheck(
	w http.ResponseWriter,
	r *http.Request,
) {
	response := HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now().UTC(),
	}

	if err := json.Write(w, http.StatusOK, response); err != nil {
		h.logger.Error(
			"failed to write health check response",
			"error", err,
		)
	}
}

// Ready godoc
// @Summary Readiness check
// @Description Checks whether the application is ready to receive traffic by verifying database connectivity.
// @Tags Health
// @Produce json
// @Success 200 {object} ReadinessResponse
// @Failure 503 {object} ReadinessResponse
// @Router /ready [get]
func (h *HealthHandler) Ready(
	w http.ResponseWriter,
	r *http.Request,
) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	checks := make(map[string]HealthCheckDetail)
	isReady := true

	// Check database connectivity.
	if h.database == nil {
		checks["database"] = HealthCheckDetail{
			Status: "unhealthy",
			Error:  "database is not initialized",
		}
		isReady = false
	} else {
		start := time.Now()

		if err := h.database.PingContext(ctx); err != nil {
			checks["database"] = HealthCheckDetail{
				Status:       "unhealthy",
				ResponseTime: time.Since(start).String(),
				Error:        "database connection failed",
			}
			isReady = false
		} else {
			checks["database"] = HealthCheckDetail{
				Status:       "healthy",
				ResponseTime: time.Since(start).String(),
			}
		}
	}

	status := http.StatusOK
	healthStatus := "healthy"

	if !isReady {
		status = http.StatusServiceUnavailable
		healthStatus = "unhealthy"
	}

	response := ReadinessResponse{
		Status:    healthStatus,
		Timestamp: time.Now().UTC(),
		Checks:    checks,
	}

	if err := json.Write(w, status, response); err != nil {
		h.logger.Error(
			"failed to write readiness check response",
			"error", err,
		)
	}
}
