package repository

import (
	"context"
	"database/sql"
	"errors"
	"uuid"

	"github.com/xinlonghe2512/codec-lens/internal/domain"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) Create(
	ctx context.Context,
	user *domain.User,
) error {
	user.ID = uuid.New()

	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO users (
				id,
				email,
				username,
				display_name,
				avatar_url,
				password_hash,
				status
		) VALUES (?, ?, ?, ?, ?, ?)`,
		user.ID.String(),
		user.Email,
		user.Username,
		user.DisplayName,
		user.AvatarURL,
		user.PasswordHash,
		user.Status,
	)

	return err
}

func (r *UserRepository) GetByID(
	ctx context.Context,
	id string,
) (*domain.User, error) {
	var user domain.User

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

func (r *UserRepository) GetByEmail(
	ctx context.Context,
	email string,
) (*domain.User, error) {
	var user domain.User

	err := r.db.QueryRowContext(
		ctx,
		`SELECT
            id,
            email,
            username,
            display_name,
            avatar_url,
            status
         FROM users
         WHERE email = ?`,
		email,
	).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.DisplayName,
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

func (r *UserRepository) UpdateDisplayNameById(
	ctx context.Context,
	id string,
	displayName string,
) (*domain.User, error) {
	result, err := r.db.ExecContext(
		ctx,
		`UPDATE users
		 SET display_name = ?
		 WHERE id = ?`,
		displayName,
		id,
	)
	if err != nil {
		return nil, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}

	if rowsAffected == 0 {
		return nil, ErrUserNotFound
	}

	var user domain.User

	err = r.db.QueryRowContext(
		ctx,
		`SELECT
			id,
			email,
			username,
			display_name,
			avatar_url,
			status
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
	if err != nil {
		return nil, err
	}

	return &user, nil
}
