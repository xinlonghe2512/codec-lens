package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/xinlonghe2512/codec-lens/internal/logger"
	"github.com/xinlonghe2512/codec-lens/internal/util/auth"
)

type AuthMiddleware struct {
	tokens TokenManager
	logger *logger.Logger
}

func NewAuthMiddleware(
	tokens TokenManager,
	logger *logger.Logger,
) *AuthMiddleware {
	return &AuthMiddleware{
		tokens: tokens,
		logger: logger,
	}
}

func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		authHeader := r.Header.Get("Authorization")
		parts := strings.Fields(authHeader)

		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			m.unauthorized(w)
			return
		}

		claims, err := m.tokens.Validate(parts[1])
		if err != nil {
			m.unauthorized(w)
			return
		}

		ctx := r.Context()
		ctx = context.WithValue(ctx, auth.UserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, auth.UserRoleKey, claims.UserRole)
		ctx = context.WithValue(ctx, auth.PermissionsKey, claims.Permissions)

		m.logger.Info(
			"user authenticated successfully",
			"user_id", claims.UserID,
			"request_id", auth.GetRequestID(r),
			"duration", time.Since(start),
		)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (m *AuthMiddleware) unauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"code":     "UNAUTHORIZED",
		"message":  "Unauthorized",
		"override": "false",
		"status":   "401",
	})
}
