package service

import (
	"context"
	"fmt"

	"github.com/xinlonghe2512/codec-lens/internal/lib/email"
)

type EmailService struct {
	emailClient *email.Client
}

func NewEmailService(
	c *email.Client,
) *EmailService {
	return &EmailService{
		emailClient: c,
	}
}

func (s *EmailService) SendWelcomeEmail(
	ctx context.Context,
	recipient string,
	name string,
) error {
	if err := s.emailClient.SendWelcomeEmail(
		recipient,
		name,
	); err != nil {
		return fmt.Errorf("failed to send welcome email: %w", err)
	}

	return nil
}
