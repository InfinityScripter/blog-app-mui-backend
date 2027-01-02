package auth

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
)

// The site and the API live on neighbour domains, so both must see the session, and sign-out must name the same domain.
func TestCookiesDomain(t *testing.T) {
	cookies := NewCookies(".example.com", 30*24*time.Hour)
	session := entities.Session{AccessToken: "access", RefreshToken: "refresh", CSRFToken: "csrf"}
	header := http.Header{}
	ctx := requestctx.WithHTTP(requestctx.WithMeta(t.Context(), requestctx.Meta{Secure: true}), header, nil)

	cookies.openSession(ctx, session)
	cookies.closeSession(ctx)
	cookies.saveState(ctx, entities.OAuthGoogle, "state")

	require.Equal(t, []string{
		"access_token=access; Path=/; Domain=example.com; Max-Age=900; HttpOnly; Secure; SameSite=None",
		"refresh_token=refresh; Path=/api/auth; Domain=example.com; Max-Age=2592000; HttpOnly; Secure; SameSite=None",
		"csrf_token=csrf; Path=/; Domain=example.com; Max-Age=2592000; Secure; SameSite=None",
		"access_token=; Path=/; Domain=example.com; Max-Age=0; HttpOnly; Secure; SameSite=None",
		"refresh_token=; Path=/api/auth; Domain=example.com; Max-Age=0; HttpOnly; Secure; SameSite=None",
		"csrf_token=; Path=/; Domain=example.com; Max-Age=0; Secure; SameSite=None",
		"oauth_state_google=state; Path=/api/auth/google/callback; Max-Age=600; HttpOnly; Secure; SameSite=Lax",
	}, header.Values("Set-Cookie"))
}
