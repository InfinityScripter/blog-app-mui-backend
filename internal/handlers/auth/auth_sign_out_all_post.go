package auth

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/auth"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	sessionservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/session"
)

// AuthSignOutAllPostHandler closes the sessions of the user on every device.
type AuthSignOutAllPostHandler struct {
	sessionService sessionservice.Service
	cookies        *Cookies
}

// NewAuthSignOutAllPostHandler creates the handler.
func NewAuthSignOutAllPostHandler(sessionService sessionservice.Service, cookies *Cookies) *AuthSignOutAllPostHandler {
	return &AuthSignOutAllPostHandler{sessionService: sessionService, cookies: cookies}
}

// Process handles POST /api/auth/sign-out-all.
func (h *AuthSignOutAllPostHandler) Process(
	ctx context.Context,
	_ api.AuthSignOutAllPostRequestObject,
) (api.AuthSignOutAllPostResponseObject, error) {
	if err := h.sessionService.CloseAll(ctx, requestctx.Actor(ctx).ID); err != nil {
		return nil, err
	}

	h.cookies.closeSession(ctx)

	return api.AuthSignOutAllPost200JSONResponse{Success: true}, nil
}
