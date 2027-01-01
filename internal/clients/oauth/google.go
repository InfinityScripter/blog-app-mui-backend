package oauth

import (
	"context"
	"net/http"
	"net/url"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/rest"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

type google struct {
	connection
}

// googleProfile is described in https://developers.google.com/identity/openid-connect/openid-connect#an-id-tokens-payload.
type googleProfile struct {
	Subject       string  `json:"sub"`
	Name          string  `json:"name"`
	Email         string  `json:"email"`
	EmailVerified *bool   `json:"email_verified"`
	Picture       *string `json:"picture"`
}

// NewGoogle creates the client of Google.
func NewGoogle(options config.OAuthClient) Client {
	return &google{connection: newConnection("google", options)}
}

// AuthorizeURL implements Client.
func (c *google) AuthorizeURL(state string) string {
	return c.authorizeURL(url.Values{"scope": {"profile email"}, "state": {state}})
}

// GetProfile implements Client.
func (c *google) GetProfile(ctx context.Context, code string) (entities.OAuthProfile, error) {
	token, err := c.exchangeCode(ctx, code)
	if err != nil {
		return entities.OAuthProfile{}, err
	}

	profile, err := rest.DoJSON[googleProfile](ctx, c.profile, rest.Request{Header: http.Header{"Authorization": {"Bearer " + token}}})
	if err != nil {
		return entities.OAuthProfile{}, refused(err, ErrProfileRefused)
	}

	// Accounts are matched by e-mail, so an address that Google did not check would open the account of another person.
	if profile.EmailVerified != nil && !*profile.EmailVerified {
		return entities.OAuthProfile{}, ErrNoEmail
	}

	return newProfile(entities.OAuthProfile{
		Provider:       entities.OAuthGoogle,
		ProviderUserID: profile.Subject,
		Email:          profile.Email,
		Name:           profile.Name,
		AvatarURL:      profile.Picture,
	})
}
