package router

import (
	"github.com/go-chi/chi/v5"

	"github.com/xinlonghe2512/codec-lens/internal/handler"
	"github.com/xinlonghe2512/codec-lens/internal/service"
)

func registerProtectedRoutes(
	r chi.Router,
	h *handler.Handlers,
	services *service.Services,
) {
	// User endpoints
	// r.Get("/users/me", h.User.GetProfile)
	// r.Put("/users/me", h.User.UpdateProfile)

	// Other protected endpoints
}
