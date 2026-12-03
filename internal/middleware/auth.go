package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/xinlonghe2512/codec-lens/internal/server"
)

type AuthMiddleware struct {
	server    *server.Server
	jwtSecret []byte
}

type JWTClaims struct {
	UserID      string   `json:"user_id"`
	UserRole    string   `json:"user_role"`
	Permissions []string `json:"permissions,omitempty"`
	jwt.RegisteredClaims
}

func NewAuthMiddleware(s *server.Server) *AuthMiddleware {
	return &AuthMiddleware{
		server:    s,
		jwtSecret: []byte(s.Config.AuthConfig.JwtSecretKey),
	}
}

func (auth *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			auth.unauthorized(w)
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			auth.unauthorized(w)
			return
		}

		token, err := jwt.ParseWithClaims(
			parts[1],
			&JWTClaims{},
			func(token *jwt.Token) (any, error) {
				if token.Method != jwt.SigningMethodHS256 {
					return nil, jwt.ErrSignatureInvalid
				}

				return auth.jwtSecret, nil
			},
		)

		if err != nil || !token.Valid {
			auth.unauthorized(w)
			return
		}

		claims, ok := token.Claims.(*JWTClaims)
		if !ok || claims.UserID == "" {
			auth.unauthorized(w)
			return
		}

		ctx := r.Context()
		ctx = context.WithValue(ctx, UserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, UserRoleKey, claims.UserRole)
		ctx = context.WithValue(ctx, "permissions", claims.Permissions)

		auth.server.Logger.Info(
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
