package auth

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/converters"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/auth"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/middleware"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	sessionservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/session"
)

// AuthRefreshPostHandler continues a session.
type AuthRefreshPostHandler struct {
	sessionService sessionservice.Service
	cookies        *Cookies
}

// NewAuthRefreshPostHandler creates the handler.
func NewAuthRefreshPostHandler(sessionService sessionservice.Service, cookies *Cookies) *AuthRefreshPostHandler {
	return &AuthRefreshPostHandler{sessionService: sessionService, cookies: cookies}
}

// Process handles POST /api/auth/refresh.
func (h *AuthRefreshPostHandler) Process(
	ctx context.Context,
	_ api.AuthRefreshPostRequestObject,
) (api.AuthRefreshPostResponseObject, error) {
	refreshToken := requestctx.Cookie(ctx, middleware.RefreshCookie)
	if refreshToken == "" {
		h.cookies.closeSession(ctx)

		return nil, apperr.Unauthorized("No refresh token")
	}

	session, user, err := h.sessionService.Refresh(ctx, refreshToken)
	if err != nil {
		// The token is dead now. Without the cookie the browser stops asking.
		h.cookies.closeSession(ctx)

		return nil, err
	}

	h.cookies.openSession(ctx, session)

	return api.AuthRefreshPost200JSONResponse{Success: true, User: converters.PublicUser(user)}, nil
}
