package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/xinlonghe2512/codec-lens/internal/lib/password"
	"github.com/xinlonghe2512/codec-lens/internal/lib/token"
	"github.com/xinlonghe2512/codec-lens/internal/model"
	"github.com/xinlonghe2512/codec-lens/internal/repository"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrInvalidInput       = errors.New("invalid input")
)

type AuthService struct {
	users    repository.UserRepository
	tokens   *token.Manager
	password *password.Hasher
}

func NewAuthService(
	users repository.UserRepository,
	tokens *token.Manager,
) *AuthService {
	return &AuthService{
		users:  users,
		tokens: tokens,
	}
}

type RegisterInput struct {
	Email    string
	Username string
	Password string
}

type LoginInput struct {
	Email    string
	Password string
}

type AuthResponse struct {
	User  *model.User `json:"user"`
	Token string      `json:"token"`
}

func (s *AuthService) Register(
	ctx context.Context,
	input RegisterInput,
) (*AuthResponse, error) {
	input.Email = strings.TrimSpace(input.Email)
	input.Username = strings.TrimSpace(input.Username)

	if input.Email == "" ||
		input.Username == "" ||
		input.Password == "" {
		return nil, ErrInvalidInput
	}

	passwordHash, err := s.password.Hash(input.Password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Email:        input.Email,
		Username:     input.Username,
		PasswordHash: passwordHash,
		Role:         model.RoleUser,
		Status:       "active",
	}

	if err := s.users.Create(ctx, user); err != nil {
		// Map the repository's unique-email error to
		// ErrEmailAlreadyExists here.
		return nil, err
	}

	accessToken, err := s.tokens.Generate(
		user.ID.String(),
		string(user.Role),
		nil,
		15*time.Minute,
	)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		User:  user,
		Token: accessToken,
	}, nil
}

func (s *AuthService) Login(
	ctx context.Context,
	input LoginInput,
) (*AuthResponse, error) {
	input.Email = strings.TrimSpace(input.Email)

	if input.Email == "" || input.Password == "" {
		return nil, ErrInvalidCredentials
	}

	user, err := s.users.GetByEmail(ctx, input.Email)
	if err != nil {
		// Avoid revealing whether an email exists.
		return nil, ErrInvalidCredentials
	}

	if err := s.password.Compare(
		user.PasswordHash,
		input.Password,
	); err != nil {
		return nil, ErrInvalidCredentials
	}

	accessToken, err := s.tokens.Generate(
		user.ID.String(),
		string(user.Role),
		nil,
		15*time.Minute,
	)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		User:  user,
		Token: accessToken,
	}, nil
}
