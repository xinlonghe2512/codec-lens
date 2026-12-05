package router

import (
	"time"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/xinlonghe2512/codec-lens/internal/handler"
	"github.com/xinlonghe2512/codec-lens/internal/middleware"
	"github.com/xinlonghe2512/codec-lens/internal/server"
	"github.com/xinlonghe2512/codec-lens/internal/service"
)

func NewRouter(s *server.Server, h *handler.Handlers, services *service.Services) *chi.Mux {
	middlewares := middleware.NewCustomMiddlewares(s)

	r := chi.NewRouter()

	// Define global middlewares
	r.Use(chiMiddleware.RequestID)              // important for rate limiting
	r.Use(chiMiddleware.ClientIPFromRemoteAddr) // import for rate limiting and analytics and tracing
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)                 // recover from crashes
	r.Use(chiMiddleware.Timeout(60 * time.Second)) // Set a timeout value on the request context (ctx), that will signal through ctx.Done() that the request has timed out and further processing should be stopped.

	// Register versioned routes
	r.Route("/api/v1", func(r chi.Router) {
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

	return r
}
