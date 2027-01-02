package auth

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/auth"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	authservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/auth"
)

// AuthVerifyPostHandler confirms an address.
type AuthVerifyPostHandler struct {
	authService  authservice.Service
	auditService auditservice.Service
}

// NewAuthVerifyPostHandler creates the handler.
func NewAuthVerifyPostHandler(authService authservice.Service, auditService auditservice.Service) *AuthVerifyPostHandler {
	return &AuthVerifyPostHandler{authService: authService, auditService: auditService}
}

// Process handles POST /api/auth/verify.
func (h *AuthVerifyPostHandler) Process(
	ctx context.Context,
	request api.AuthVerifyPostRequestObject,
) (api.AuthVerifyPostResponseObject, error) {
	user, err := h.authService.Verify(ctx, normalizeEmail(request.Body.Email), codeText(request.Body.Code))
	if err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, userEvent("auth.email_verified", user, nil))

	return api.AuthVerifyPost200JSONResponse{Success: true, Message: "Email successfully verified"}, nil
}
