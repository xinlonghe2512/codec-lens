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
	users  repository.UserRepository
	tokens *token.Manager
	hasher *password.Hasher
}

func NewAuthService(
	users repository.UserRepository,
	tokens *token.Manager,
) *AuthService {
	return &AuthService{
		users:  users,
		tokens: tokens,
		hasher: password.NewHasher(),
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

type AuthResult struct {
	User  *model.User
	Token string
}

func (s *AuthService) Register(
	ctx context.Context,
	input RegisterInput,
) (*AuthResult, error) {
	input.Email = strings.TrimSpace(input.Email)
	input.Username = strings.TrimSpace(input.Username)

	if input.Email == "" ||
		input.Username == "" ||
		input.Password == "" {
		return nil, ErrInvalidInput
	}

	passwordHash, err := s.hasher.Hash(input.Password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Email:        input.Email,
		Username:     input.Username,
		PasswordHash: passwordHash,
		Role:         model.RoleUser,
	}

	if err := s.users.Create(ctx, user); err != nil {
		if errors.Is(err, repository.ErrEmailAlreadyExists) {
			return nil, ErrEmailAlreadyExists
		}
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

	return &AuthResult{
		User:  user,
		Token: accessToken,
	}, nil
}

func (s *AuthService) Login(
	ctx context.Context,
	input LoginInput,
) (*AuthResult, error) {
	input.Email = strings.TrimSpace(input.Email)

	if input.Email == "" || input.Password == "" {
		return nil, ErrInvalidCredentials
	}

	user, err := s.users.GetByEmail(ctx, input.Email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if err := s.hasher.Compare(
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

	return &AuthResult{
		User:  user,
		Token: accessToken,
	}, nil
}
