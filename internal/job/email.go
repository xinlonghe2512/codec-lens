package job

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/xinlonghe2512/codec-lens/internal/lib/email"
	"github.com/xinlonghe2512/codec-lens/internal/logger"
)

type EmailHandler struct {
	email  EmailProvider
	logger *logger.Logger
}

func NewEmailHandler(
	email EmailProvider,
	logger *logger.Logger,
) *EmailHandler {
	return &EmailHandler{
		email:  email,
		logger: logger,
	}
}

type EmailPayload struct {
	Recipient string            `json:"recipient"`
	Template  email.Template    `json:"template"`
	Data      map[string]string `json:"data"`
}

var _ Handler = (*EmailHandler)(nil)

func (h *EmailHandler) HandleEmail(
	ctx context.Context,
	job Job,
) error {
	var payload EmailPayload

	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return fmt.Errorf("failed to decode email payload: %w", err)
	}

	if payload.Recipient == "" {
		return fmt.Errorf("email recipient is required")
	}

	if payload.Template == "" {
		return fmt.Errorf("email template is required")
	}

	if err := h.email.SendEmail(
		payload.Recipient,
		payload.Template,
		payload.Data,
	); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	h.logger.Info(
		"email sent successfully",
		"recipient", payload.Recipient,
		"template", payload.Template,
	)

	return nil
}
