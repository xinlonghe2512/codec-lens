package service

import (
	"context"
	"strings"

	"github.com/xinlonghe2512/codec-lens/internal/model"
	"github.com/xinlonghe2512/codec-lens/internal/repository"
)

type UserService struct {
	users repository.UserRepository
}

func NewUserService(users repository.UserRepository) *UserService {
	return &UserService{
		users: users,
	}
}

type UpdateDisplayNameInput struct {
	DisplayName string
}

func (s *UserService) GetByID(
	ctx context.Context,
	id string,
) (*model.User, error) {
	id = strings.TrimSpace(id)

	if id == "" {
		return nil, ErrInvalidInput
	}

	return s.users.GetByID(ctx, id)
}

func (s *UserService) GetByEmail(
	ctx context.Context,
	email string,
) (*model.User, error) {
	email = strings.TrimSpace(strings.ToLower(email))

	if email == "" {
		return nil, ErrInvalidInput
	}

	return s.users.GetByEmail(ctx, email)
}

func (s *UserService) UpdateDisplayName(
	ctx context.Context,
	id string,
	displayName string,
) (string, error) {
	displayName = strings.TrimSpace(displayName)

	if displayName == "" {
		return "", ErrInvalidInput
	}

	user, err := s.users.UpdateDisplayNameById(
		ctx,
		id,
		displayName,
	)
	if err != nil {
		return "", err
	}

	return user.DisplayName, nil
}
