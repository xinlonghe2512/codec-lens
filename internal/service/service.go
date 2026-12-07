package service

import (
	"fmt"
	"time"

	"github.com/xinlonghe2512/codec-lens/internal/lib/password"
	"github.com/xinlonghe2512/codec-lens/internal/lib/token"
	"github.com/xinlonghe2512/codec-lens/internal/repository"
	"github.com/xinlonghe2512/codec-lens/internal/server"
)

type Services struct {
	Auth  *AuthService
	User  *UserService
	Email *EmailService
}

func NewServices(
	s *server.Server,
	r *repository.Repositories,
) (*Services, error) {
	// Initialize token manager
	tokenManager, err := token.NewManager(
		s.Config.AuthConfig.JwtSecretKey,
		s.Config.AuthConfig.JwtIssuer,
		s.Config.AuthConfig.JwtAudience,
		time.Duration(s.Config.AuthConfig.JwtAccessTokenTTL)*time.Second,
	)
	if err != nil {
		return nil, fmt.Errorf("initialize token manager: %w", err)
	}

	// Initialize password hasher
	passwordHasher := password.NewHasher()

	return &Services{
		Auth: NewAuthService(
			r.User,
			tokenManager,
			passwordHasher,
			s.Logger,
		),
		User: NewUserService(
			r.User,
			s.Logger,
		),
		Email: NewEmailService(
			s.Config.IntegrationConfig.ResendAPIKey,
			s.JobService,
			s.Logger,
		),
	}, nil
}
