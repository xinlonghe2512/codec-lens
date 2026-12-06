package router

import (
	"github.com/go-chi/chi/v5"

	"github.com/xinlonghe2512/codec-lens/internal/handler"
)

func registerSystemRoutes(
	router chi.Router,
	handler *handler.Handlers,
) {
	// Healthcheck endpoints
	router.Get("/health", handler.Health.HealthCheck)

	// OpenAPI endpoints
	router.Get("/docs/*", handler.OpenAPI.ServeOpenAPIUI)

	// ...
}
