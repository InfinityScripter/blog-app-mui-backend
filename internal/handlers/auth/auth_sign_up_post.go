package auth

import (
	"context"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/auth"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	authservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/auth"
)

// AuthSignUpPostHandler creates an account.
type AuthSignUpPostHandler struct {
	authService  authservice.Service
	auditService auditservice.Service
}

// NewAuthSignUpPostHandler creates the handler.
func NewAuthSignUpPostHandler(authService authservice.Service, auditService auditservice.Service) *AuthSignUpPostHandler {
	return &AuthSignUpPostHandler{authService: authService, auditService: auditService}
}

// Process handles POST /api/auth/sign-up.
func (h *AuthSignUpPostHandler) Process(
	ctx context.Context,
	request api.AuthSignUpPostRequestObject,
) (api.AuthSignUpPostResponseObject, error) {
	user, created, err := h.authService.SignUp(ctx, authservice.SignUpForm{
		Email:    normalizeEmail(request.Body.Email),
		Password: request.Body.Password,
		Name:     strings.TrimSpace(request.Body.FirstName) + " " + strings.TrimSpace(request.Body.LastName),
	})
	if err != nil {
		return nil, err
	}

	response := api.AuthSignUpPost201JSONResponse{
		Message: "User created successfully. Please check your email for verification code.",
	}
	if !created {
		return response, nil
	}

	h.auditService.Record(ctx, userEvent("auth.signup", user, map[string]any{
		"method":                     "password",
		"personalDataConsentVersion": entities.PersonalDataConsentVersion,
	}))

	response.User = &api.SignUpUser{Id: user.ID, Email: user.Email, Name: user.Name, IsEmailVerified: user.IsEmailVerified}

	return response, nil
}
