package handler

import (
	"github.com/xinlonghe2512/codec-lens/internal/server"
	"github.com/xinlonghe2512/codec-lens/internal/service"
)

type Handlers struct {
	Health  *HealthHandler
	OpenAPI *OpenAPIHandler
	Auth    *AuthHandler
	User    *UserHandler
}

func NewHandlers(
	s *server.Server,
	services *service.Services,
) *Handlers {
	return &Handlers{
		// System Routes Handlers
		Health: NewHealthHandler(
			s.Database,
			s.Logger,
		),
		OpenAPI: NewOpenAPIHandler(),

		// Public Routes Handlers
		Auth: NewAuthHandler(
			services.Auth,
			services.Email,
			s.Logger,
		),

		// Private Routes Handlers
		User: NewUserHandler(
			services.User,
			s.Logger,
		),
	}
}
