package handler

import (
	"context"

	"github.com/xinlonghe2512/codec-lens/internal/model"
)

type UserService interface {
	GetByID(ctx context.Context, id string) (*model.User, error)
	Update(ctx context.Context, id string, req UpdateUserRequest) error
}
