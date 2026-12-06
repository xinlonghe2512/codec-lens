package service

import (
	"github.com/xinlonghe2512/codec-lens/internal/repository"
	"github.com/xinlonghe2512/codec-lens/internal/server"
)

type Services struct {
	Auth  *AuthService
	User  *UserService
	Email *EmailService
}

func NewServices(s *server.Server, r *repository.Repositories) (*Services, error) {
	return &Services{
		Auth: NewAuthService(
			r.User,
			s.TokenManager,
		),
		User: NewUserService(
			r.User,
		),
		Email: NewEmailService(
			s.EmailClient,
		),
	}, nil
}
