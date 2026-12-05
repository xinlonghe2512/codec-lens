package job

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/xinlonghe2512/codec-lens/internal/logger"
	"github.com/xinlonghe2512/codec-lens/internal/model"
)

type UserLookup interface {
	GetByID(ctx context.Context, id string) (*model.User, error)
}

type EmailSender interface {
	SendWelcomeEmail(
		ctx context.Context,
		recipient string,
		name string,
	) error
}
type EmailHandler struct {
	userRepo     UserLookup
	emailService EmailSender
	logger       *logger.Logger
}

func NewEmailHandler(
	userRepo UserLookup,
	emailService EmailSender,
	logger *logger.Logger,
) *EmailHandler {
	return &EmailHandler{
		userRepo:     userRepo,
		emailService: emailService,
		logger:       logger,
	}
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

	if payload.UserID == "" {
		return fmt.Errorf("user ID is required")
	}

	user, err := h.userRepo.GetByID(ctx, payload.UserID)
	if err != nil {
		return fmt.Errorf("failed to retrieve user: %w", err)
	}

	if err := h.emailService.SendWelcomeEmail(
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
