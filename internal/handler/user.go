package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/xinlonghe2512/codec-lens/internal/domain"
	"github.com/xinlonghe2512/codec-lens/internal/logger"
	"github.com/xinlonghe2512/codec-lens/internal/middleware"
	"github.com/xinlonghe2512/codec-lens/internal/repository"
	"github.com/xinlonghe2512/codec-lens/internal/service"
	"github.com/xinlonghe2512/codec-lens/internal/util/json"
)

type UserHandler struct {
	user   *service.UserService
	logger *logger.Logger
}

func NewUserHandler(
	user *service.UserService,
	logger *logger.Logger,
) *UserHandler {
	return &UserHandler{
		user:   user,
		logger: logger,
	}
}

type UserResponse struct {
	ID          string `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Email       string `json:"email" example:"user@example.com"`
	Username    string `json:"username" example:"johndoe"`
	DisplayName string `json:"displayName" example:"John Doe"`
	AvatarURL   string `json:"avatarUrl" example:"https://example.com/avatar.png"`
	Status      string `json:"status" example:"active"`
}

type UserErrorResponse struct {
	Error string `json:"error" example:"invalid input"`
}

type UpdateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type UpdateDisplayNameResponse struct {
	DisplayName string `json:"displayName" example:"John Doe"`
}

// userToResponse converts a user model into an HTTP response.
func userToResponse(user *domain.User) UserResponse {
	return UserResponse{
		ID:          user.ID.String(),
		Email:       user.Email,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		AvatarURL:   user.AvatarURL,
		Status:      string(user.Status),
	}
}

// writeJSON writes a JSON response and logs encoding errors.
func (h *UserHandler) writeJSON(
	w http.ResponseWriter,
	status int,
	data any,
) {
	if err := json.Write(w, status, data); err != nil {
		h.logger.Error(
			"failed to write JSON response",
			"error", err,
		)
	}
}

// writeError writes a standardized JSON error response.
func (h *UserHandler) writeError(
	w http.ResponseWriter,
	status int,
	message string,
) {
	h.writeJSON(w, status, UserErrorResponse{
		Error: message,
	})
}

// GetMe godoc
// @Summary Get current user
// @Description Retrieve the authenticated user's profile.
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} UserResponse
// @Failure 401 {object} UserErrorResponse
// @Failure 404 {object} UserErrorResponse
// @Failure 500 {object} UserErrorResponse
// @Router /users/me [get]
func (h *UserHandler) GetMe(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID := middleware.GetUserID(r)

	if userID == "" {
		h.writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	user, err := h.user.GetByID(r.Context(), userID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			h.writeError(w, http.StatusBadRequest, "invalid user ID")

		case errors.Is(err, repository.ErrUserNotFound):
			h.writeError(w, http.StatusNotFound, "user not found")

		default:
			h.logger.Error("failed to retrieve user", "error", err)
			h.writeError(w, http.StatusInternalServerError, "failed to retrieve user")
		}

		return
	}

	h.writeJSON(w, http.StatusOK, userToResponse(user))
}

// GetByEmail godoc
// @Summary Get user by email address
// @Description Retrieve a user by their email address.
// @Tags Users
// @Produce json
// @Param email query string true "User email address" example(user@example.com)
// @Success 200 {object} UserResponse
// @Failure 400 {object} UserErrorResponse
// @Failure 404 {object} UserErrorResponse
// @Failure 500 {object} UserErrorResponse
// @Router /users [get]
func (h *UserHandler) GetByEmail(
	w http.ResponseWriter,
	r *http.Request,
) {
	email := strings.TrimSpace(r.URL.Query().Get("email"))

	if email == "" {
		h.writeError(w, http.StatusBadRequest, "email is required")
		return
	}

	user, err := h.user.GetByEmail(r.Context(), email)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			h.writeError(w, http.StatusBadRequest, "invalid email")

		case errors.Is(err, repository.ErrUserNotFound):
			h.writeError(w, http.StatusNotFound, "user not found")

		default:
			h.logger.Error("failed to retrieve user by email", "error", err)
			h.writeError(w, http.StatusInternalServerError, "failed to retrieve user")
		}

		return
	}

	h.writeJSON(w, http.StatusOK, userToResponse(user))
}

// UpdateDisplayName godoc
// @Summary Update user's display name
// @Description Update the authenticated user's display name.
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body service.UpdateDisplayNameInput true "New display name"
// @Success 200 {object} UpdateDisplayNameResponse
// @Failure 400 {object} UserErrorResponse
// @Failure 401 {object} UserErrorResponse
// @Failure 404 {object} UserErrorResponse
// @Failure 500 {object} UserErrorResponse
// @Router /users/me/display-name [patch]
func (h *UserHandler) UpdateDisplayName(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID := middleware.GetUserID(r)

	if userID == "" {
		h.writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var input service.UpdateDisplayNameInput

	if err := json.Read(r, &input); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	displayName, err := h.user.UpdateDisplayName(
		r.Context(),
		userID,
		input.DisplayName,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			h.writeError(w, http.StatusBadRequest, "display name is required")

		case errors.Is(err, repository.ErrUserNotFound):
			h.writeError(w, http.StatusNotFound, "user not found")

		default:
			h.logger.Error("failed to update display name", "error", err)
			h.writeError(w, http.StatusInternalServerError, "failed to update display name")
		}

		return
	}

	h.writeJSON(w, http.StatusOK, UpdateDisplayNameResponse{
		DisplayName: displayName,
	})
}
