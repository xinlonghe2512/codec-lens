package service

import (
	"context"
	"fmt"

	"github.com/xinlonghe2512/codec-lens/internal/server"
)

type EmailService struct {
	server *server.Server
}

func NewEmailService(s *server.Server) *EmailService {
	return &EmailService{
		server: s,
	}
}

func (s *EmailService) SendWelcomeEmail(
	ctx context.Context,
	recipient string,
	name string,
) error {
	if err := s.server.EmailClient.SendWelcomeEmail(
		recipient,
		name,
	); err != nil {
		return fmt.Errorf("failed to send welcome email: %w", err)
	}

	return nil
}
