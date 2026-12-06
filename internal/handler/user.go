package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/xinlonghe2512/codec-lens/internal/json"
	"github.com/xinlonghe2512/codec-lens/internal/logger"
	"github.com/xinlonghe2512/codec-lens/internal/middleware"
	"github.com/xinlonghe2512/codec-lens/internal/repository"
	"github.com/xinlonghe2512/codec-lens/internal/service"
)

type UserHandler struct {
	user   *service.UserService
	logger *logger.Logger
}

func NewUserHandler(user *service.UserService, logger *logger.Logger) *UserHandler {
	return &UserHandler{
		user:   user,
		logger: logger,
	}
}

type UserHTTPResponse struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarUrl"`
	Status      string `json:"status"`
}

type UserHTTPErrorResponse struct {
	Error string `json:"error" example:"invalid input"`
}

type UpdateDisplayNameHTTPResponse struct {
	DisplayName string `json:"displayName"`
}

type UpdateDisplayNameHTTPErrorResponse struct {
	Error string `json:"error" example:"invalid input"`
}

// GetMe godoc
// @Summary Get current user
// @Description Retrieve the authenticated user's profile.
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} UserHTTPResponse
// @Failure 401 {object} UserHTTPErrorResponse
// @Router /users/me [get]
func (h *UserHandler) GetMe(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID := middleware.GetUserID(r)

	if userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	user, err := h.user.GetByID(r.Context(), userID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			http.Error(w, "invalid user ID", http.StatusBadRequest)

		case errors.Is(err, repository.ErrUserNotFound):
			http.Error(w, "user not found", http.StatusNotFound)

		default:
			http.Error(w, "failed to retrieve user", http.StatusInternalServerError)
		}

		return
	}

	json.Write(w, http.StatusOK, UserHTTPResponse{
		ID:          user.ID.String(),
		Email:       user.Email,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		AvatarURL:   user.AvatarURL,
		Status:      string(user.Status),
	})
}

func (h *UserHandler) GetByEmail(
	w http.ResponseWriter,
	r *http.Request,
) {
	email := strings.TrimSpace(r.URL.Query().Get("email"))

	if email == "" {
		http.Error(w, "email is required", http.StatusBadRequest)
		return
	}

	user, err := h.user.GetByEmail(r.Context(), email)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			http.Error(w, "invalid email", http.StatusBadRequest)

		case errors.Is(err, repository.ErrUserNotFound):
			http.Error(w, "user not found", http.StatusNotFound)

		default:
			http.Error(w, "failed to retrieve user", http.StatusInternalServerError)
		}

		return
	}

	json.Write(w, http.StatusOK, UserHTTPResponse{
		ID:          user.ID.String(),
		Email:       user.Email,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		AvatarURL:   user.AvatarURL,
		Status:      string(user.Status),
	})
}

func (h *UserHandler) UpdateDisplayName(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID := middleware.GetUserID(r)

	if userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var input service.UpdateDisplayNameInput

	if err := json.Read(r, &input); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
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
			http.Error(w, "display name is required", http.StatusBadRequest)

		case errors.Is(err, repository.ErrUserNotFound):
			http.Error(w, "user not found", http.StatusNotFound)

		default:
			http.Error(w, "failed to update display name", http.StatusInternalServerError)
		}

		return
	}

	json.Write(w, http.StatusOK, UpdateDisplayNameHTTPResponse{
		DisplayName: displayName,
	})
}
