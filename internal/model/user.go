package model

import (
	"time"
)

type userStatus string

const (
	UserStatusActive    userStatus = "active"
	UserStatusSuspended userStatus = "suspended"
	UserStatusPending   userStatus = "pending"
	UserStatusDeleted   userStatus = "deleted"
)

type User struct {
	Base

	Email       string `json:"email" db:"email"`
	Username    string `json:"username" db:"username"`
	FirstName   string `json:"firstName" db:"first_name"`
	LastName    string `json:"lastName" db:"last_name"`
	DisplayName string `json:"displayName" db:"display_name"`
	AvatarURL   string `json:"avatarUrl" db:"avatar_url"`

	PasswordHash    string     `json:"-" db:"password_hash"`
	EmailVerifiedAt *time.Time `json:"emailVerifiedAt,omitempty" db:"email_verified_at"`

	Status      userStatus `json:"status" db:"status"`
	LastLoginAt *time.Time `json:"lastLoginAt,omitempty" db:"last_login_at"`
}
