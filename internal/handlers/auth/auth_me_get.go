package auth

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/converters"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/auth"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	accountservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/account"
)

// AuthMeGetHandler shows the signed-in user.
type AuthMeGetHandler struct {
	accountService accountservice.Service
}

// NewAuthMeGetHandler creates the handler.
func NewAuthMeGetHandler(accountService accountservice.Service) *AuthMeGetHandler {
	return &AuthMeGetHandler{accountService: accountService}
}

// Process handles GET /api/auth/me.
func (h *AuthMeGetHandler) Process(
	ctx context.Context,
	_ api.AuthMeGetRequestObject,
) (api.AuthMeGetResponseObject, error) {
	user, err := h.accountService.GetUser(ctx, requestctx.Actor(ctx).ID)
	if err != nil {
		return nil, err
	}

	return api.AuthMeGet200JSONResponse{User: converters.PublicUser(user)}, nil
}
