package job

import (
	"context"

	"github.com/xinlonghe2512/codec-lens/internal/model"
)

type UserRepository interface {
	GetByID(
		ctx context.Context,
		id string,
	) (*model.User, error)
}

type EmailClient interface {
	SendWelcomeEmail(
		ctx context.Context,
		recipient string,
		name string,
	) error
}
