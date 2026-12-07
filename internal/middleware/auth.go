package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/xinlonghe2512/codec-lens/internal/config"
	"github.com/xinlonghe2512/codec-lens/internal/lib/token"
	"github.com/xinlonghe2512/codec-lens/internal/logger"
)

type AuthMiddleware struct {
	tokens *token.Manager
	logger *logger.Logger
}

func NewAuthMiddleware(
	config *config.AuthConfig,
	logger *logger.Logger,
) *AuthMiddleware {
	// Initialize token manager
	tokens, err := token.NewManager(
		config.JwtSecretKey,
		config.JwtIssuer,
		config.JwtAudience,
		time.Duration(config.JwtAccessTokenTTL)*time.Second,
	)
	if err != nil {
		return nil
	}

	return &AuthMiddleware{
		tokens: tokens,
		logger: logger,
	}
}

func (auth *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		authHeader := r.Header.Get("Authorization")
		parts := strings.Fields(authHeader)

		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			auth.unauthorized(w)
			return
		}

		claims, err := auth.tokens.Validate(parts[1])
		if err != nil {
			auth.unauthorized(w)
			return
		}

		ctx := r.Context()
		ctx = context.WithValue(ctx, UserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, UserRoleKey, claims.UserRole)
		ctx = context.WithValue(ctx, PermissionsKey, claims.Permissions)

		auth.logger.Info(
			"user authenticated successfully",
			"user_id", claims.UserID,
			"request_id", GetRequestID(r),
			"duration", time.Since(start),
		)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (auth *AuthMiddleware) unauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"code":     "UNAUTHORIZED",
		"message":  "Unauthorized",
		"override": "false",
		"status":   "401",
	})
}
