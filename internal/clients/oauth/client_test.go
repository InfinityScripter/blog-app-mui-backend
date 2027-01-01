package oauth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

// answer is what a provider returns for one call.
type answer struct {
	status int
	body   string
}

func newOptions(t *testing.T, token, profile answer) config.OAuthClient {
	t.Helper()

	reply := func(answer answer) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(answer.status)
			_, _ = w.Write([]byte(answer.body))
		}
	}

	mux := http.NewServeMux()
	mux.Handle("POST /token", reply(token))
	mux.Handle("GET /profile", reply(profile))

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return config.OAuthClient{
		AuthorizeURL: "https://provider.example/authorize",
		TokenURL:     server.URL + "/token",
		ProfileURL:   server.URL + "/profile",
		ClientID:     "client",
		ClientSecret: "secret",
		RedirectURL:  "https://api.example/callback",
	}
}

func TestGetProfile(t *testing.T) {
	token := answer{status: 200, body: `{"access_token":"token"}`}

	cases := []struct {
		name           string
		create         func(config.OAuthClient) Client
		token, profile answer
		want           entities.OAuthProfile
		err            error
	}{
		{
			name:    "google",
			create:  NewGoogle,
			token:   token,
			profile: answer{status: 200, body: `{"sub":"1","email":" A@B.com ","email_verified":true,"name":"Ann","picture":"/a.png"}`},
			want: entities.OAuthProfile{
				Provider: entities.OAuthGoogle, ProviderUserID: "1", Email: "a@b.com", Name: "Ann", AvatarURL: new("/a.png"),
			},
		},
		{
			name:    "google without a name and a picture",
			create:  NewGoogle,
			token:   token,
			profile: answer{status: 200, body: `{"sub":"1","email":"a@b.com"}`},
			want:    entities.OAuthProfile{Provider: entities.OAuthGoogle, ProviderUserID: "1", Email: "a@b.com", Name: "a@b.com"},
		},
		{
			name:    "google did not check the address",
			create:  NewGoogle,
			token:   token,
			profile: answer{status: 200, body: `{"sub":"1","email":"a@b.com","email_verified":false}`},
			err:     ErrNoEmail,
		},
		{
			name:    "yandex without a real name",
			create:  NewYandex,
			token:   token,
			profile: answer{status: 200, body: `{"id":"1","display_name":"ann","default_email":"a@b.com"}`},
			want:    entities.OAuthProfile{Provider: entities.OAuthYandex, ProviderUserID: "1", Email: "a@b.com", Name: "ann"},
		},
		{
			name:    "no id",
			create:  NewYandex,
			token:   token,
			profile: answer{status: 200, body: `{"default_email":"a@b.com"}`},
			err:     ErrProfileRefused,
		},
		{name: "code is refused", create: NewYandex, token: answer{status: 400, body: `{}`}, err: ErrTokenRefused},
		{name: "no token", create: NewYandex, token: answer{status: 200, body: `{}`}, err: ErrTokenRefused},
		{name: "profile is refused", create: NewYandex, token: token, profile: answer{status: 403}, err: ErrProfileRefused},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			profile, err := tc.create(newOptions(t, tc.token, tc.profile)).GetProfile(t.Context(), "code")

			require.ErrorIs(t, err, tc.err)

			if tc.err == nil {
				require.Equal(t, tc.want, profile)
			}
		})
	}
}

func TestGetProfileBrokenAnswerIsNotARefusal(t *testing.T) {
	_, err := NewYandex(newOptions(t, answer{status: 200, body: "<html>"}, answer{})).GetProfile(t.Context(), "code")

	require.Error(t, err)
	require.NotErrorIs(t, err, ErrTokenRefused)
}
