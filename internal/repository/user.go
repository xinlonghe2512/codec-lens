package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/xinlonghe2512/codec-lens/internal/model"
)

var ErrUserNotFound = errors.New("user not found")

// Interface
type UserRepository interface {
	GetByID(ctx context.Context, id string) (*model.User, error)
}

// Implementation
type userRepository struct {
	db *sql.DB
}

// Constructor
func newUserRepository(db *sql.DB) UserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) GetByID(
	ctx context.Context,
	id string,
) (*model.User, error) {
	var user model.User

	err := r.db.QueryRowContext(
		ctx,
		`SELECT id, email, username, display_name, avatar_url, status
         FROM users
         WHERE id = ?`,
		id,
	).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.DisplayName,
		&user.AvatarURL,
		&user.Status,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}

	if err != nil {
		return nil, err
	}

	return &user, nil
}
