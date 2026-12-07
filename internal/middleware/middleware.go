package middleware

import (
	"github.com/xinlonghe2512/codec-lens/internal/server"
)

type Middlewares struct {
	Auth *AuthMiddleware
}

func NewCustomMiddlewares(s *server.Server) *Middlewares {
	return &Middlewares{
		Auth: NewAuthMiddleware(
			&s.Config.AuthConfig,
			s.Logger,
		),
	}
}
