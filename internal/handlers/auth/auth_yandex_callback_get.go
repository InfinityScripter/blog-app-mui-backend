package auth

import (
	"context"
	"errors"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/oauth"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/auth"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// AuthYandexCallbackGetHandler receives the browser from Yandex.
type AuthYandexCallbackGetHandler struct {
	callback *Callback
}

// NewAuthYandexCallbackGetHandler creates the handler.
func NewAuthYandexCallbackGetHandler(callback *Callback) *AuthYandexCallbackGetHandler {
	return &AuthYandexCallbackGetHandler{callback: callback}
}

// Process handles GET /api/auth/yandex/callback.
func (h *AuthYandexCallbackGetHandler) Process(
	ctx context.Context,
	request api.AuthYandexCallbackGetRequestObject,
) (api.AuthYandexCallbackGetResponseObject, error) {
	if code := utils.Value(request.Params.Error); code != "" {
		return h.callback.refuseByProvider(entities.OAuthYandex, code, "yandex_denied"), nil
	}

	code := utils.Value(request.Params.Code)
	if code == "" {
		return h.callback.refuse("yandex_no_code"), nil
	}

	if !h.callback.cookies.takeState(ctx, entities.OAuthYandex, utils.Value(request.Params.State)) {
		return h.callback.refuse("yandex_state"), nil
	}

	return h.callback.signIn(ctx, entities.OAuthYandex, code, explainYandex), nil
}

func explainYandex(err error) string {
	switch {
	case errors.Is(err, oauth.ErrTokenRefused):
		return "yandex_token"
	case errors.Is(err, oauth.ErrProfileRefused):
		return "yandex_userinfo"
	case errors.Is(err, oauth.ErrNoEmail):
		return "yandex_email"
	default:
		return "yandex_unknown"
	}
}
