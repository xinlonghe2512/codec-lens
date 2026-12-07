package service

import (
	"context"
	"fmt"

	"github.com/xinlonghe2512/codec-lens/internal/lib/email"
	"github.com/xinlonghe2512/codec-lens/internal/logger"
)

type EmailService struct {
	email  EmailClient
	logger *logger.Logger
}

func NewEmailService(
	emailProviderApiKey string,
	logger *logger.Logger,
) *EmailService {
	// Initialize email client
	email, err := email.NewClient(emailProviderApiKey, logger)
	if err != nil {
		return nil
	}

	return &EmailService{
		email:  email,
		logger: logger,
	}
}

func (s *EmailService) SendWelcomeEmail(
	ctx context.Context,
	recipient string,
	name string,
) error {
	data := map[string]string{
		"Username": name,
	}

	err := s.email.SendEmail(
		recipient,
		email.TemplateWelcome,
		data,
	)
	if err != nil {
		return fmt.Errorf("failed to send welcome email: %w", err)
	}

	return nil
}
