package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/xinlonghe2512/codec-lens/internal/handler"
)

func registerPublicRoutes(
	router chi.Router,
	handler *handler.Handlers,
) {
	// Health check
	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("all good"))
	})

	// Ping endpoint
	router.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("pong"))
	})

	// Authentication endpoints
	router.Post("/auth/login", handler.Auth.Login)
	router.Post("/auth/register", handler.Auth.Login)
}
