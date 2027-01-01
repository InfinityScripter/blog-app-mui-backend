package auth

import (
	"context"
	"errors"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/converters"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/auth"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	authservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/auth"
	sessionservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/session"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// AuthSignInPostHandler signs a person in with a password.
type AuthSignInPostHandler struct {
	authService  authservice.Service
	auditService auditservice.Service
	cookies      *Cookies
}

// NewAuthSignInPostHandler creates the handler.
func NewAuthSignInPostHandler(
	authService authservice.Service,
	auditService auditservice.Service,
	cookies *Cookies,
) *AuthSignInPostHandler {
	return &AuthSignInPostHandler{authService: authService, auditService: auditService, cookies: cookies}
}

// Process handles POST /api/auth/sign-in.
func (h *AuthSignInPostHandler) Process(
	ctx context.Context,
	request api.AuthSignInPostRequestObject,
) (api.AuthSignInPostResponseObject, error) {
	hasConsent := utils.Value(request.Body.PersonalDataConsent)
	if hasConsent != (utils.Value(request.Body.PersonalDataConsentVersion) != "") {
		return nil, apperr.BadRequest("Consent and its version must be provided together")
	}

	user, session, err := h.authService.SignIn(ctx, authservice.SignInForm{
		Email:    normalizeEmail(request.Body.Email),
		Password: request.Body.Password,
		Consent:  hasConsent,
	})
	if err != nil {
		h.auditService.Record(ctx, failedSignIn(err))

		return nil, err
	}

	h.cookies.openSession(ctx, session)
	h.auditService.Record(ctx, userEvent("auth.login.succeeded", user, map[string]any{"method": "password"}))

	return api.AuthSignInPost200JSONResponse{AccessToken: session.AccessToken, User: converters.PublicUser(user)}, nil
}

// failedSignIn describes the refusal without the address: the trail keeps no personal data.
func failedSignIn(err error) entities.AuditEvent {
	action, reason := "auth.login.failed", "invalid"

	switch {
	case errors.Is(err, sessionservice.ErrAccountLocked):
		action, reason = "auth.account.locked", "account_locked"
	case errors.Is(err, sessionservice.ErrConsentRequired):
		action, reason = "auth.consent.required", "consent_required"
	}

	return entities.AuditEvent{
		Action:     action,
		TargetType: targetTypeUser,
		Metadata:   map[string]any{"method": "password", "reason": reason},
	}
}
