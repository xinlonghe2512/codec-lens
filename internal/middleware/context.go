package middleware

import (
	"context"
	"net/http"

	chiMiddleware "github.com/go-chi/chi/v5/middleware"
)

type contextKey string

const (
	UserIDKey      contextKey = "user_id"
	UserRoleKey    contextKey = "user_role"
	PermissionsKey contextKey = "permissions"
)

func GetUserID(r *http.Request) string {
	userID, _ := r.Context().Value(UserIDKey).(string)
	return userID
}

func GetUserRole(r *http.Request) string {
	userRole, _ := r.Context().Value(UserRoleKey).(string)
	return userRole
}

func GetPermissions(r *http.Request) []string {
	permissions, _ := r.Context().Value(PermissionsKey).([]string)
	return permissions
}

func GetRequestID(r *http.Request) string {
	return chiMiddleware.GetReqID(r.Context())
}

func SetUserContext(
	ctx context.Context,
	userID string,
	userRole string,
	permissions []string,
) context.Context {
	ctx = context.WithValue(ctx, UserIDKey, userID)
	ctx = context.WithValue(ctx, UserRoleKey, userRole)
	ctx = context.WithValue(ctx, PermissionsKey, permissions)

	return ctx
}
