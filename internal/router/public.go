package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/xinlonghe2512/codec-lens/internal/handler"
	"github.com/xinlonghe2512/codec-lens/internal/service"
)

func registerPublicRoutes(
	r chi.Router,
	h *handler.Handlers,
	services *service.Services,
) {
	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("all good"))
	})

	// Ping endpoint
	r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("pong"))
	})

	// Authentication endpoints
	// r.Post("/auth/login", h.Auth.Login)
	// r.Post("/auth/register", h.Auth.Register)
}
