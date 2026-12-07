package middleware

import (
	"time"

	"github.com/xinlonghe2512/codec-lens/internal/lib/token"
	"github.com/xinlonghe2512/codec-lens/internal/server"
)

type Middlewares struct {
	Auth *AuthMiddleware
}

func NewCustomMiddlewares(s *server.Server) *Middlewares {
	// Initialize token manager
	tokenManager, err := token.NewManager(
		s.Config.AuthConfig.JwtSecretKey,
		s.Config.AuthConfig.JwtIssuer,
		s.Config.AuthConfig.JwtAudience,
		time.Duration(s.Config.AuthConfig.JwtAccessTokenTTL)*time.Second,
	)
	if err != nil {
		return nil
	}

	return &Middlewares{
		Auth: NewAuthMiddleware(
			tokenManager,
			s.Logger,
		),
	}
}
