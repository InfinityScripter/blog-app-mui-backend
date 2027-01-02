package auth

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/auth"
	authservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/auth"
)

// AuthResendVerificationPostHandler sends a new code for an address.
type AuthResendVerificationPostHandler struct {
	authService authservice.Service
}

// NewAuthResendVerificationPostHandler creates the handler.
func NewAuthResendVerificationPostHandler(authService authservice.Service) *AuthResendVerificationPostHandler {
	return &AuthResendVerificationPostHandler{authService: authService}
}

// Process handles POST /api/auth/resend-verification.
func (h *AuthResendVerificationPostHandler) Process(
	ctx context.Context,
	request api.AuthResendVerificationPostRequestObject,
) (api.AuthResendVerificationPostResponseObject, error) {
	if err := h.authService.ResendVerification(ctx, normalizeEmail(request.Body.Email)); err != nil {
		return nil, err
	}

	return api.AuthResendVerificationPost200JSONResponse{
		Message: "If an unverified account exists for this email, a code has been sent.",
	}, nil
}
