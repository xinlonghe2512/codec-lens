package router

import (
	"github.com/go-chi/chi/v5"

	"github.com/xinlonghe2512/codec-lens/internal/handler"
)

func registerProtectedRoutes(
	router chi.Router,
	handler *handler.Handlers,
) {
	// User endpoints
	// router.Get("/users/me", handler.User.GetProfile)
	// router.Put("/users/me", handler.User.UpdateProfile)

	// Other protected endpoints
}
