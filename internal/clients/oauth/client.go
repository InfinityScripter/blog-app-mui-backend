// Package oauth asks Google and Yandex who the person is.
package oauth

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/rest"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const callTimeout = 10 * time.Second

// Steps that a provider can refuse. Any other error means that it did not answer properly.
var (
	ErrTokenRefused   = errors.New("the provider did not exchange the code")
	ErrProfileRefused = errors.New("the provider did not show the profile")
	ErrNoEmail        = errors.New("the profile has no e-mail")
)

//go:generate go tool mockgen -source=client.go -destination=mocks/client.go -package=mocks

// Client talks to one provider.
type Client interface {
	IsConfigured() bool
	// AuthorizeURL returns the page where the person signs in. The provider sends the state back.
	AuthorizeURL(state string) string
	// GetProfile exchanges the code from the callback for the profile of the person.
	GetProfile(ctx context.Context, code string) (entities.OAuthProfile, error)
}

// connection has what both providers do in the same way.
type connection struct {
	options config.OAuthClient
	token   *rest.Client
	profile *rest.Client
}

func newConnection(name string, options config.OAuthClient) connection {
	return connection{
		options: options,
		token:   rest.New(name+" token", options.TokenURL, callTimeout),
		profile: rest.New(name+" profile", options.ProfileURL, callTimeout),
	}
}

// IsConfigured implements Client.
func (c *connection) IsConfigured() bool {
	return c.options.ClientID != "" && c.options.ClientSecret != ""
}

func (c *connection) authorizeURL(query url.Values) string {
	query.Set("response_type", "code")
	query.Set("client_id", c.options.ClientID)
	query.Set("redirect_uri", c.options.RedirectURL)

	return c.options.AuthorizeURL + "?" + query.Encode()
}

func (c *connection) exchangeCode(ctx context.Context, code string) (string, error) {
	answer, err := rest.DoJSON[struct {
		AccessToken string `json:"access_token"`
	}](ctx, c.token, rest.Request{
		Method: http.MethodPost,
		Form: url.Values{
			"grant_type":    {"authorization_code"},
			"code":          {code},
			"client_id":     {c.options.ClientID},
			"client_secret": {c.options.ClientSecret},
			"redirect_uri":  {c.options.RedirectURL},
		},
	})
	if err != nil {
		return "", refused(err, ErrTokenRefused)
	}

	if answer.AccessToken == "" {
		return "", ErrTokenRefused
	}

	return answer.AccessToken, nil
}

// refused adds the step to an error when the provider answered with a failure status.
func refused(err, step error) error {
	if _, ok := errors.AsType[*rest.StatusError](err); ok {
		return errors.Join(step, err)
	}

	return err
}

// newProfile checks the fields that an account cannot live without.
func newProfile(profile entities.OAuthProfile) (entities.OAuthProfile, error) {
	profile.Email = strings.ToLower(strings.TrimSpace(profile.Email))

	if profile.Email == "" {
		return profile, ErrNoEmail
	}

	if profile.ProviderUserID == "" {
		return profile, ErrProfileRefused
	}

	if profile.Name == "" {
		profile.Name = profile.Email
	}

	return profile, nil
}
