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
	router.Get("/users/me/id", handler.User.GetMe)
	router.Get("/users/me/email", handler.User.GetByEmail)
	router.Patch("/users/me/displayname", handler.User.UpdateDisplayName)

	// ...
}
