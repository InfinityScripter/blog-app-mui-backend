package auth

import (
	"context"
	"crypto/subtle"
	"net/http"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/middleware"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
)

const (
	sessionPath = "/"
	// refreshPath keeps the refresh token away from requests that do not need it.
	refreshPath  = "/api/auth"
	accessMaxAge = 15 * time.Minute
	stateMaxAge  = 10 * time.Minute
	expired      = -time.Second
)

// Cookies writes and reads the cookies of a browser session.
type Cookies struct {
	domain     string
	refreshTTL time.Duration
}

// NewCookies creates the helper. domain lets the site on a neighbour domain send the cookies too, it may be empty.
func NewCookies(domain string, refreshTTL time.Duration) *Cookies {
	return &Cookies{domain: domain, refreshTTL: refreshTTL}
}

func (c *Cookies) openSession(ctx context.Context, session entities.Session) {
	c.writeSession(ctx, session, accessMaxAge, c.refreshTTL)
}

func (c *Cookies) closeSession(ctx context.Context) {
	c.writeSession(ctx, entities.Session{}, expired, expired)
}

func (c *Cookies) writeSession(ctx context.Context, session entities.Session, accessAge, refreshAge time.Duration) {
	access := newCookie(ctx, middleware.AccessCookie, session.AccessToken, sessionPath, accessAge)
	refresh := newCookie(ctx, middleware.RefreshCookie, session.RefreshToken, refreshPath, refreshAge)
	csrf := newCookie(ctx, middleware.CSRFCookie, session.CSRFToken, sessionPath, refreshAge) //nolint:gosec // The page must read it.
	csrf.HttpOnly = false

	for _, cookie := range []*http.Cookie{access, refresh, csrf} {
		cookie.Domain = c.domain

		// The site and the API have different origins. Browsers accept None only together with Secure.
		if cookie.Secure {
			cookie.SameSite = http.SameSiteNoneMode
		}

		write(ctx, cookie)
	}
}

// saveState remembers in the browser which sign-in it started.
func (c *Cookies) saveState(ctx context.Context, provider entities.OAuthProvider, state string) {
	write(ctx, newCookie(ctx, stateCookie(provider), state, statePath(provider), stateMaxAge))
}

// takeState removes the remembered state and compares it with the state from the callback.
// Without it another site could sign the person in to an account of its own.
func (c *Cookies) takeState(ctx context.Context, provider entities.OAuthProvider, received string) bool {
	expected := requestctx.Cookie(ctx, stateCookie(provider))
	write(ctx, newCookie(ctx, stateCookie(provider), "", statePath(provider), expired))

	return expected != "" && subtle.ConstantTimeCompare([]byte(expected), []byte(received)) == 1
}

func stateCookie(provider entities.OAuthProvider) string {
	return "oauth_state_" + string(provider)
}

func statePath(provider entities.OAuthProvider) string {
	return "/api/auth/" + string(provider) + "/callback"
}

func newCookie(ctx context.Context, name, value, path string, age time.Duration) *http.Cookie {
	return &http.Cookie{ //nolint:gosec // Secure is off only for a developer without HTTPS, production always has it.
		Name:     name,
		Value:    value,
		Path:     path,
		MaxAge:   int(age / time.Second),
		HttpOnly: true,
		Secure:   requestctx.GetMeta(ctx).Secure,
		SameSite: http.SameSiteLaxMode,
	}
}

func write(ctx context.Context, cookie *http.Cookie) {
	requestctx.Header(ctx).Add("Set-Cookie", cookie.String())
}
