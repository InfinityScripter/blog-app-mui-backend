package auth

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/auth"
	oauthservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/oauth"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// AuthYandexGetHandler sends the browser to Yandex.
type AuthYandexGetHandler struct {
	oauthService oauthservice.Service
	cookies      *Cookies
}

// NewAuthYandexGetHandler creates the handler.
func NewAuthYandexGetHandler(oauthService oauthservice.Service, cookies *Cookies) *AuthYandexGetHandler {
	return &AuthYandexGetHandler{oauthService: oauthService, cookies: cookies}
}

// Process handles GET /api/auth/yandex.
func (h *AuthYandexGetHandler) Process(
	ctx context.Context,
	_ api.AuthYandexGetRequestObject,
) (api.AuthYandexGetResponseObject, error) {
	state := utils.RandomToken()

	address, err := h.oauthService.AuthorizeURL(entities.OAuthYandex, state)
	if err != nil {
		return nil, err
	}

	h.cookies.saveState(ctx, entities.OAuthYandex, state)

	return redirect(address), nil
}
