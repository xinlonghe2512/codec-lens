package handler

import (
	"net/http"

	"github.com/xinlonghe2512/codec-lens/internal/logger"
	"github.com/xinlonghe2512/codec-lens/internal/service"
	"github.com/xinlonghe2512/codec-lens/internal/util/json"
)

type AuthHandler struct {
	auth   *service.AuthService
	email  *service.EmailService
	logger *logger.Logger
}

func NewAuthHandler(
	auth *service.AuthService,
	email *service.EmailService,
	logger *logger.Logger,
) *AuthHandler {
	return &AuthHandler{
		auth:   auth,
		logger: logger,
	}
}

type AuthResponse struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	AvatarURL   string `json:"avatar_url"`
	Status      string `json:"status"`
	Token       string `json:"token"`
}

type AuthErrorResponse struct {
	Error string `json:"error" example:"invalid input"`
}

// Register godoc
// @Summary Register a new user
// @Description Register a new user account.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body service.RegisterInput true "Registration details"
// @Success 201 {object} AuthResponse
// @Failure 400 {object} AuthErrorResponse
// @Failure 409 {object} AuthErrorResponse
// @Router /auth/register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var input service.RegisterInput

	if err := json.Read(r, &input); err != nil {
		json.Write(w, http.StatusBadRequest, AuthErrorResponse{
			Error: "invalid request body",
		})
		return
	}

	result, err := h.auth.Register(r.Context(), input)
	if err != nil {
		h.logger.Error("failed to register user", "error", err)

		json.Write(w, http.StatusBadRequest, AuthErrorResponse{
			Error: err.Error(),
		})
		return
	}

	// Send welcome email without failing registration.
	if h.email != nil {
		if err := h.email.SendWelcomeEmail(
			r.Context(),
			input.Email,
			input.Username,
		); err != nil {
			h.logger.Error("failed to send welcome email", "error", err)
		}
	}

	json.Write(w, http.StatusCreated, result)
}

// Login godoc
// @Summary Login
// @Description Authenticate using email and password.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body service.LoginInput true "Login credentials"
// @Success 200 {object} AuthResponse
// @Failure 401 {object} AuthErrorResponse
// @Router /auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input service.LoginInput

	if err := json.Read(r, &input); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	result, err := h.auth.Login(r.Context(), input)
	if err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	json.Write(w, http.StatusOK, result)
}
