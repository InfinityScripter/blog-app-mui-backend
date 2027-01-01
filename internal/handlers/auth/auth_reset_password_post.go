package auth

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/auth"
	authservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/auth"
)

// AuthResetPasswordPostHandler sends a code for a new password.
type AuthResetPasswordPostHandler struct {
	authService authservice.Service
}

// NewAuthResetPasswordPostHandler creates the handler.
func NewAuthResetPasswordPostHandler(authService authservice.Service) *AuthResetPasswordPostHandler {
	return &AuthResetPasswordPostHandler{authService: authService}
}

// Process handles POST /api/auth/reset-password.
func (h *AuthResetPasswordPostHandler) Process(
	ctx context.Context,
	request api.AuthResetPasswordPostRequestObject,
) (api.AuthResetPasswordPostResponseObject, error) {
	if err := h.authService.SendResetCode(ctx, normalizeEmail(request.Body.Email)); err != nil {
		return nil, err
	}

	return api.AuthResetPasswordPost200JSONResponse{
		Message: "If an account exists for that email, a password reset code has been sent.",
	}, nil
}
