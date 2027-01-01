package oauth

import (
	"cmp"
	"context"
	"net/http"
	"net/url"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/rest"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

type yandex struct {
	connection
}

// yandexProfile is described in https://yandex.ru/dev/id/doc/en/user-information.
type yandexProfile struct {
	ID              string `json:"id"`
	RealName        string `json:"real_name"`
	DisplayName     string `json:"display_name"`
	DefaultEmail    string `json:"default_email"`
	DefaultAvatarID string `json:"default_avatar_id"`
}

// NewYandex creates the client of Yandex.
func NewYandex(options config.OAuthClient) Client {
	return &yandex{connection: newConnection("yandex", options)}
}

// AuthorizeURL implements Client.
func (c *yandex) AuthorizeURL(state string) string {
	return c.authorizeURL(url.Values{"state": {state}})
}

// GetProfile implements Client.
func (c *yandex) GetProfile(ctx context.Context, code string) (entities.OAuthProfile, error) {
	token, err := c.exchangeCode(ctx, code)
	if err != nil {
		return entities.OAuthProfile{}, err
	}

	profile, err := rest.DoJSON[yandexProfile](ctx, c.profile, rest.Request{
		Query:  url.Values{"format": {"json"}},
		Header: http.Header{"Authorization": {"OAuth " + token}},
	})
	if err != nil {
		return entities.OAuthProfile{}, refused(err, ErrProfileRefused)
	}

	var avatarURL *string
	if profile.DefaultAvatarID != "" {
		avatarURL = new("https://avatars.yandex.net/get-yapic/" + profile.DefaultAvatarID + "/islands-200")
	}

	return newProfile(entities.OAuthProfile{
		Provider:       entities.OAuthYandex,
		ProviderUserID: profile.ID,
		Email:          profile.DefaultEmail,
		Name:           cmp.Or(profile.RealName, profile.DisplayName),
		AvatarURL:      avatarURL,
	})
}
