package auth

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/auth"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	oauthservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/oauth"
)

// AuthOauthConsentPostHandler finishes a sign-in through a provider.
type AuthOauthConsentPostHandler struct {
	oauthService oauthservice.Service
	auditService auditservice.Service
	cookies      *Cookies
}

// NewAuthOauthConsentPostHandler creates the handler.
func NewAuthOauthConsentPostHandler(
	oauthService oauthservice.Service,
	auditService auditservice.Service,
	cookies *Cookies,
) *AuthOauthConsentPostHandler {
	return &AuthOauthConsentPostHandler{oauthService: oauthService, auditService: auditService, cookies: cookies}
}

// Process handles POST /api/auth/oauth/consent.
func (h *AuthOauthConsentPostHandler) Process(
	ctx context.Context,
	request api.AuthOauthConsentPostRequestObject,
) (api.AuthOauthConsentPostResponseObject, error) {
	user, session, err := h.oauthService.AcceptConsent(ctx, request.Body.Token)
	if err != nil {
		return nil, err
	}

	h.cookies.openSession(ctx, session)
	h.auditService.Record(ctx, userEvent("auth.oauth.consent.completed", user, map[string]any{
		"personalDataConsentVersion": entities.PersonalDataConsentVersion,
	}))

	return api.AuthOauthConsentPost200JSONResponse{Success: true}, nil
}
