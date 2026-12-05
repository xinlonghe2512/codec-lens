package service

import (
	"github.com/xinlonghe2512/codec-lens/internal/repository"
	"github.com/xinlonghe2512/codec-lens/internal/server"
)

type Services struct {
	Email *EmailService
}

func NewServices(s *server.Server, repos *repository.Repositories) (*Services, error) {
	emailService := NewEmailService(s)

	return &Services{
		Email: emailService,
	}, nil
}
