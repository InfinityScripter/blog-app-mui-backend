package auth

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/auth"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

const googleFailed = "google_failed"

// AuthGoogleCallbackGetHandler receives the browser from Google.
type AuthGoogleCallbackGetHandler struct {
	callback *Callback
}

// NewAuthGoogleCallbackGetHandler creates the handler.
func NewAuthGoogleCallbackGetHandler(callback *Callback) *AuthGoogleCallbackGetHandler {
	return &AuthGoogleCallbackGetHandler{callback: callback}
}

// Process handles GET /api/auth/google/callback.
func (h *AuthGoogleCallbackGetHandler) Process(
	ctx context.Context,
	request api.AuthGoogleCallbackGetRequestObject,
) (api.AuthGoogleCallbackGetResponseObject, error) {
	if !h.callback.cookies.takeState(ctx, entities.OAuthGoogle, utils.Value(request.Params.State)) {
		return h.callback.refuse("google_state"), nil
	}

	if code := utils.Value(request.Params.Error); code != "" {
		return h.callback.refuseByProvider(entities.OAuthGoogle, code, googleFailed), nil
	}

	code := utils.Value(request.Params.Code)
	if code == "" {
		return h.callback.refuse(googleFailed), nil
	}

	return h.callback.signIn(ctx, entities.OAuthGoogle, code, func(error) string { return googleFailed }), nil
}
