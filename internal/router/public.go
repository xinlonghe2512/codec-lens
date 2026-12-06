package router

import (
	"github.com/go-chi/chi/v5"

	"github.com/xinlonghe2512/codec-lens/internal/handler"
)

func registerPublicRoutes(
	router chi.Router,
	handler *handler.Handlers,
) {
	// Authentication endpoints
	router.Post("/auth/login", handler.Auth.Login)
	router.Post("/auth/register", handler.Auth.Register)

	// ...
}
