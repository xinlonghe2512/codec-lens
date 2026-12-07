package service

import (
	"encoding/json"
	"fmt"

	"github.com/xinlonghe2512/codec-lens/internal/job"
	"github.com/xinlonghe2512/codec-lens/internal/lib/email"
	"github.com/xinlonghe2512/codec-lens/internal/logger"
)

type EmailService struct {
	jobService *job.JobService
	logger     *logger.Logger
}

var _ EmailEnqueuer = (*EmailService)(nil)

func NewEmailService(
	jobService *job.JobService,
	logger *logger.Logger,
) *EmailService {
	return &EmailService{
		jobService: jobService,
		logger:     logger,
	}
}

func (s *EmailService) EnqueueEmail(
	recipient string,
	template email.Template,
	data map[string]string,
) error {
	payload, err := json.Marshal(job.EmailPayload{
		Recipient: recipient,
		Template:  template,
		Data:      data,
	})
	if err != nil {
		return fmt.Errorf(
			"failed to encode email payload: %w",
			err,
		)
	}

	if err := s.jobService.Enqueue(job.Job{
		Type:    job.JobTypeEmail,
		Payload: payload,
	}); err != nil {
		return fmt.Errorf(
			"failed to enqueue email: %w",
			err,
		)
	}

	return nil
}
