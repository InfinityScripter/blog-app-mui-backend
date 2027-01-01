package webpush_test

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	library "github.com/SherClockHolmes/webpush-go"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/webpush"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

func newClient(t *testing.T, subject string) (webpush.Client, entities.DogsPushSubscription) {
	t.Helper()

	privateKey, publicKey, err := library.GenerateVAPIDKeys()
	require.NoError(t, err)

	client := webpush.New(config.Dogs{VAPIDPublicKey: publicKey, VAPIDPrivateKey: privateKey, VAPIDSubject: subject})

	// A browser gives 16 random bytes.
	auth := base64.RawURLEncoding.EncodeToString(make([]byte, 16))

	return client, entities.DogsPushSubscription{P256dh: publicKey, Auth: auth}
}

func TestSendStatuses(t *testing.T) {
	client, subscription := newClient(t, "")

	tests := map[int]func(t *testing.T, err error){
		http.StatusCreated:             func(t *testing.T, err error) { t.Helper(); require.NoError(t, err) },
		http.StatusNotFound:            func(t *testing.T, err error) { t.Helper(); require.ErrorIs(t, err, webpush.ErrGone) },
		http.StatusGone:                func(t *testing.T, err error) { t.Helper(); require.ErrorIs(t, err, webpush.ErrGone) },
		http.StatusInternalServerError: func(t *testing.T, err error) { t.Helper(); require.ErrorContains(t, err, "500") },
	}

	for status, check := range tests {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
			defer server.Close()

			subscription.Endpoint = server.URL + "/secret"

			check(t, client.Send(t.Context(), subscription, []byte("{}")))
		})
	}
}

func TestSendDoesNotFollowRedirects(t *testing.T) {
	client, subscription := newClient(t, "")
	followed := false

	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { followed = true }))
	defer target.Close()

	server := httptest.NewServer(http.RedirectHandler(target.URL, http.StatusTemporaryRedirect))
	defer server.Close()

	subscription.Endpoint = server.URL

	require.Error(t, client.Send(t.Context(), subscription, []byte("{}")))
	assert.False(t, followed)
}

// Push services refuse "mailto:mailto:".
func TestSubject(t *testing.T) {
	for given, want := range map[string]string{
		"mailto:admin@teacher.dog": "mailto:admin@teacher.dog",
		"admin@teacher.dog":        "mailto:admin@teacher.dog",
		"https://teacher.dog":      "https://teacher.dog",
	} {
		t.Run(given, func(t *testing.T) {
			client, subscription := newClient(t, given)
			claims := jwt.MapClaims{}

			server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				token, _, _ := strings.Cut(strings.TrimPrefix(r.Header.Get("Authorization"), "vapid t="), ",")
				_, _, err := jwt.NewParser().ParseUnverified(token, claims)
				assert.NoError(t, err)
			}))
			defer server.Close()

			subscription.Endpoint = server.URL

			require.NoError(t, client.Send(t.Context(), subscription, []byte("{}")))
			assert.Equal(t, want, claims["sub"])
		})
	}
}
