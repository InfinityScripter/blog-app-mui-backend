package auth

import (
	"context"
	"net/url"

	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/auth"
	oauthservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/oauth"
)

// accessDenied is the code of a provider for a person who refused.
const accessDenied = "access_denied"

// Callback finishes a sign-in after the provider sent the browser back. Every outcome is a page of the site.
type Callback struct {
	oauthService oauthservice.Service
	cookies      *Cookies
	frontendURL  string
	logger       *zap.Logger
}

// NewCallback creates the part that the callbacks of both providers use. frontendURL is the address of the site.
func NewCallback(oauthService oauthservice.Service, cookies *Cookies, frontendURL string, logger *zap.Logger) *Callback {
	return &Callback{oauthService: oauthService, cookies: cookies, frontendURL: frontendURL, logger: logger}
}

// signIn uses the code of the provider. explain turns an error into the value of oauthError.
func (c *Callback) signIn(
	ctx context.Context,
	provider entities.OAuthProvider,
	code string,
	explain func(err error) string,
) api.RedirectResponse {
	result, err := c.oauthService.SignIn(ctx, provider, code)
	if err != nil {
		c.logger.Warn("Cannot sign in through a provider", zap.String("provider", string(provider)), zap.Error(err))

		return c.refuse(explain(err))
	}

	if result.ConsentToken != "" {
		// The part after # stays in the browser and does not get into logs.
		return redirect(c.frontendURL + "/auth/oauth-consent#token=" + url.QueryEscape(result.ConsentToken))
	}

	c.cookies.openSession(ctx, result.Session)

	return redirect(c.frontendURL + "/auth/success")
}

// refuseByProvider answers to an error that the provider reported. Only access_denied is a choice of the person,
// any other code means wrong settings or a failure of the provider.
func (c *Callback) refuseByProvider(provider entities.OAuthProvider, code, reason string) api.RedirectResponse {
	if code != accessDenied {
		c.logger.Warn("A provider reported an error", zap.String("provider", string(provider)), zap.String("code", code))
	}

	return c.refuse(reason)
}

func (c *Callback) refuse(reason string) api.RedirectResponse {
	return redirect(c.frontendURL + "/auth/jwt/sign-in?oauthError=" + reason)
}

func redirect(address string) api.RedirectResponse {
	return api.RedirectResponse{Headers: api.RedirectResponseHeaders{Location: address}}
}
