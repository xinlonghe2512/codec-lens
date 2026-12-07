package service

import (
	"context"
	"time"

	model "github.com/xinlonghe2512/codec-lens/internal/domain"
	"github.com/xinlonghe2512/codec-lens/internal/lib/email"
	"github.com/xinlonghe2512/codec-lens/internal/lib/token"
)

type UserRepository interface {
	Create(
		ctx context.Context,
		user *model.User,
	) error
	GetByID(
		ctx context.Context,
		id string,
	) (*model.User, error)

	GetByEmail(
		ctx context.Context,
		email string,
	) (*model.User, error)

	UpdateDisplayNameById(
		ctx context.Context,
		id string,
		displayName string,
	) (*model.User, error)
}

type EmailEnqueuer interface {
	EnqueueEmail(
		recipient string,
		template email.Template,
		data map[string]string,
	) error
}

type TokenManager interface {
	Generate(
		userID string,
		userRole string,
		permissions []string,
		duration time.Duration,
	) (string, error)

	Validate(token string) (*token.Claims, error)
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hashedPassword, password string) error
}
