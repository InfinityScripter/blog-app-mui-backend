package auth

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/auth"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
)

// When a provider stops working for everybody, the log is the only place that tells why.
func TestCallbackLogsErrorOfProvider(t *testing.T) {
	cases := []struct {
		code string
		want []string
	}{
		{code: "server_error", want: []string{"google: server_error", "yandex: server_error"}},
		{code: "access_denied"},
	}

	for _, tc := range cases {
		t.Run(tc.code, func(t *testing.T) {
			// arrange
			core, logs := observer.New(zap.WarnLevel)
			callback := NewCallback(nil, NewCookies("", time.Hour), "https://site.example", zap.New(core))

			request := &http.Request{Header: http.Header{"Cookie": {"oauth_state_google=state"}}}
			ctx := requestctx.WithHTTP(t.Context(), http.Header{}, request)

			// act
			google, err := NewAuthGoogleCallbackGetHandler(callback).Process(ctx, api.AuthGoogleCallbackGetRequestObject{
				Params: api.AuthGoogleCallbackGetParams{State: new("state"), Error: &tc.code},
			})
			require.NoError(t, err)

			yandex, err := NewAuthYandexCallbackGetHandler(callback).Process(ctx, api.AuthYandexCallbackGetRequestObject{
				Params: api.AuthYandexCallbackGetParams{Error: &tc.code},
			})
			require.NoError(t, err)

			// assert
			require.Equal(t, redirect("https://site.example/auth/jwt/sign-in?oauthError=google_failed"), google)
			require.Equal(t, redirect("https://site.example/auth/jwt/sign-in?oauthError=yandex_denied"), yandex)

			var got []string

			for _, entry := range logs.All() {
				fields := entry.ContextMap()
				got = append(got, fields["provider"].(string)+": "+fields["code"].(string))
			}

			require.Equal(t, tc.want, got)
		})
	}
}
