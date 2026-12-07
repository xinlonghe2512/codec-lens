package job

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/xinlonghe2512/codec-lens/internal/logger"
)

type EmailHandler struct {
	users  UserRepository
	email  EmailClient
	logger *logger.Logger
}

func NewEmailHandler(
	users UserRepository,
	email EmailClient,
	logger *logger.Logger,
) *EmailHandler {
	return &EmailHandler{
		users:  users,
		email:  email,
		logger: logger,
	}
}

type WelcomeEmailPayload struct {
	Username string `json:"username"`
}

// handleWelcomeEmail handles welcome email jobs.
func (h *EmailHandler) HandleWelcomeEmail(
	ctx context.Context,
	job Job,
) error {
	var payload WelcomeEmailPayload

	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return fmt.Errorf(
			"failed to decode welcome email payload: %w",
			err,
		)
	}

	if payload.Username == "" {
		return fmt.Errorf("username is required")
	}

	user, err := h.users.GetByID(ctx, payload.Username)
	if err != nil {
		return fmt.Errorf("failed to retrieve user: %w", err)
	}

	if err := h.email.SendWelcomeEmail(
		ctx,
		user.Email,
		user.Username,
	); err != nil {
		return fmt.Errorf("failed to send welcome email: %w", err)
	}

	h.logger.Info(
		"welcome email sent",
		"user_id", user.ID,
	)

	return nil
}
