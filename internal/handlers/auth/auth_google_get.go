package auth

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/auth"
	oauthservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/oauth"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// AuthGoogleGetHandler sends the browser to Google.
type AuthGoogleGetHandler struct {
	oauthService oauthservice.Service
	cookies      *Cookies
}

// NewAuthGoogleGetHandler creates the handler.
func NewAuthGoogleGetHandler(oauthService oauthservice.Service, cookies *Cookies) *AuthGoogleGetHandler {
	return &AuthGoogleGetHandler{oauthService: oauthService, cookies: cookies}
}

// Process handles GET /api/auth/google.
func (h *AuthGoogleGetHandler) Process(
	ctx context.Context,
	_ api.AuthGoogleGetRequestObject,
) (api.AuthGoogleGetResponseObject, error) {
	state := utils.RandomToken()

	address, err := h.oauthService.AuthorizeURL(entities.OAuthGoogle, state)
	if err != nil {
		return nil, err
	}

	h.cookies.saveState(ctx, entities.OAuthGoogle, state)

	return redirect(address), nil
}
