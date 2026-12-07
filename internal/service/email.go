package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/xinlonghe2512/codec-lens/internal/job"
	"github.com/xinlonghe2512/codec-lens/internal/lib/email"
	"github.com/xinlonghe2512/codec-lens/internal/logger"
)

type EmailService struct {
	email      *email.Client
	jobService *job.JobService
	logger     *logger.Logger
}

func NewEmailService(
	emailProviderApiKey string,
	jobService *job.JobService,
	logger *logger.Logger,
) *EmailService {
	// Initialize email client
	email, err := email.NewClient(emailProviderApiKey, logger)
	if err != nil {
		return nil
	}

	return &EmailService{
		email:      email,
		jobService: jobService,
		logger:     logger,
	}
}

func (s *EmailService) SendWelcomeEmail(
	ctx context.Context,
	recipient string,
	name string,
) error {
	payload, err := json.Marshal(
		job.WelcomeEmailPayload{
			Username: name,
		},
	)
	if err != nil {
		return fmt.Errorf(
			"failed to encode welcome email payload: %w",
			err,
		)
	}

	if err := s.jobService.Enqueue(job.Job{
		Type:    job.JobTypeWelcomeEmail,
		Payload: payload,
	}); err != nil {
		return fmt.Errorf(
			"failed to enqueue welcome email: %w",
			err,
		)
	}

	return nil
}
