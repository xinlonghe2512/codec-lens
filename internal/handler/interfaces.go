package handler

import (
	"context"

	"github.com/xinlonghe2512/codec-lens/internal/domain"
)

type UserService interface {
	GetByID(ctx context.Context, id string) (*domain.User, error)
	Update(ctx context.Context, id string, req UpdateUserRequest) error
}
