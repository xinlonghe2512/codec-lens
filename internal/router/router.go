package router

import (
	"fmt"
	"time"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/xinlonghe2512/codec-lens/internal/handler"
	"github.com/xinlonghe2512/codec-lens/internal/middleware"
	"github.com/xinlonghe2512/codec-lens/internal/server"
	"github.com/xinlonghe2512/codec-lens/internal/service"
)

func NewRouter(s *server.Server, h *handler.Handlers, services *service.Services, apiVersion int) *chi.Mux {
	router := chi.NewRouter()

	middlewares := middleware.NewCustomMiddlewares(s)

	// Define global middlewares
	router.Use(chiMiddleware.RequestID)              // important for rate limiting
	router.Use(chiMiddleware.ClientIPFromRemoteAddr) // import for rate limiting and analytics and tracing
	router.Use(chiMiddleware.Logger)
	router.Use(chiMiddleware.Recoverer)                 // recover from crashes
	router.Use(chiMiddleware.Timeout(60 * time.Second)) // Set a timeout value on the request context (ctx), that will signal through ctx.Done() that the request has timed out and further processing should be stopped.

	// Register system routes
	registerSystemRoutes(router, h)

	// Register versioned routes
	router.Route(fmt.Sprintf("/api/v%d", apiVersion), func(r chi.Router) {
		// Public routes
		r.Group(func(r chi.Router) {
			registerPublicRoutes(r, h)
		})

		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(middlewares.Auth.RequireAuth)
			registerProtectedRoutes(r, h)
		})
	})

	return router
}
