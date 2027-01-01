package auth

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/auth"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	authservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/auth"
)

// AuthUpdatePasswordPostHandler sets a new password with a code.
type AuthUpdatePasswordPostHandler struct {
	authService  authservice.Service
	auditService auditservice.Service
}

// NewAuthUpdatePasswordPostHandler creates the handler.
func NewAuthUpdatePasswordPostHandler(authService authservice.Service, auditService auditservice.Service) *AuthUpdatePasswordPostHandler {
	return &AuthUpdatePasswordPostHandler{authService: authService, auditService: auditService}
}

// Process handles POST /api/auth/update-password.
func (h *AuthUpdatePasswordPostHandler) Process(
	ctx context.Context,
	request api.AuthUpdatePasswordPostRequestObject,
) (api.AuthUpdatePasswordPostResponseObject, error) {
	body := request.Body

	user, err := h.authService.ResetPassword(ctx, normalizeEmail(body.Email), codeText(body.Code), body.Password)
	if err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, userEvent("auth.password_reset", user, nil))

	return api.AuthUpdatePasswordPost200JSONResponse{Message: "Password has been updated successfully"}, nil
}
