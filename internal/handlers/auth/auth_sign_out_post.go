package auth

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/auth"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/middleware"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	sessionservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/session"
)

// AuthSignOutPostHandler closes this session.
type AuthSignOutPostHandler struct {
	sessionService sessionservice.Service
	cookies        *Cookies
}

// NewAuthSignOutPostHandler creates the handler.
func NewAuthSignOutPostHandler(sessionService sessionservice.Service, cookies *Cookies) *AuthSignOutPostHandler {
	return &AuthSignOutPostHandler{sessionService: sessionService, cookies: cookies}
}

// Process handles POST /api/auth/sign-out.
func (h *AuthSignOutPostHandler) Process(
	ctx context.Context,
	_ api.AuthSignOutPostRequestObject,
) (api.AuthSignOutPostResponseObject, error) {
	h.cookies.closeSession(ctx)

	if refreshToken := requestctx.Cookie(ctx, middleware.RefreshCookie); refreshToken != "" {
		if err := h.sessionService.Close(ctx, refreshToken); err != nil {
			return nil, err
		}
	}

	return api.AuthSignOutPost200JSONResponse{Success: true}, nil
}
