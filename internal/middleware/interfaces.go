package middleware

import (
	"time"

	"github.com/xinlonghe2512/codec-lens/internal/lib/token"
)

type TokenManager interface {
	Generate(
		userID string,
		userRole string,
		permissions []string,
		duration time.Duration,
	) (string, error)

	Validate(token string) (*token.Claims, error)
}
