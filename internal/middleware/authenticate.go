package middleware

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
)

// Names of the cookies and of the header that protect a browser session.
const (
	AccessCookie  = "access_token"
	RefreshCookie = "refresh_token"
	CSRFCookie    = "csrf_token"
	CSRFHeader    = "X-CSRF-Token"
)

const (
	bearerPrefix      = "Bearer "
	messageCSRFFailed = "CSRF validation failed"
)

// authenticate checks access and puts the actor into the context.
func (p *Protector) authenticate(r *http.Request, policy Policy) (*http.Request, error) {
	bearer, hasBearer := strings.CutPrefix(r.Header.Get("Authorization"), bearerPrefix)
	isService := hasBearer && p.options.BotAPIToken != "" && equal(bearer, p.options.BotAPIToken)

	if isService && policy.RejectServiceToken {
		return nil, apperr.Forbidden("Forbidden: service token")
	}

	switch policy.Auth {
	case AuthNone:
		if policy.CSRF && !hasBearer && !HasValidCSRF(r) {
			return nil, apperr.Forbidden(messageCSRFFailed)
		}

		return r, nil
	case AuthDogsAdmin:
		if !hasBearer || p.options.DogsAdmin == nil || !p.options.DogsAdmin.VerifySession(bearer) {
			return nil, apperr.Unauthorized(apperr.MessageUnauthorized)
		}

		return r, nil
	case AuthOptional, AuthUser, AuthAdmin:
	}

	actor, err := p.findActor(r, bearer, isService)
	if err != nil {
		if policy.Auth == AuthOptional {
			return r, nil
		}

		return nil, err
	}

	if policy.Auth == AuthAdmin && !actor.IsAdmin() {
		return nil, apperr.Forbidden("Forbidden: admin only")
	}

	return r.WithContext(requestctx.WithActor(r.Context(), actor)), nil
}

// findActor accepts the service token, a bearer token and the session cookie, in this order.
func (p *Protector) findActor(r *http.Request, bearer string, isService bool) (*entities.Actor, error) {
	if isService {
		return p.options.BotOwner.FindBotOwner(r.Context())
	}

	token := bearer

	if token == "" {
		cookie, err := r.Cookie(AccessCookie)
		if err != nil || cookie.Value == "" {
			return nil, apperr.Unauthorized(apperr.MessageUnauthorized)
		}

		// A browser adds the cookie by itself, so a change also needs the token from the page.
		if isChange(r.Method) && !HasValidCSRF(r) {
			return nil, apperr.Forbidden(messageCSRFFailed)
		}

		token = cookie.Value
	}

	actor, err := p.options.Tokens.VerifyAccess(token)
	if err != nil {
		return nil, apperr.Unauthorized("Invalid or expired token")
	}

	return actor, nil
}

// HasValidCSRF compares the CSRF cookie with the CSRF header. Another site can send the cookie but cannot read it.
func HasValidCSRF(r *http.Request) bool {
	cookie, err := r.Cookie(CSRFCookie)
	header := r.Header.Get(CSRFHeader)

	return err == nil && cookie.Value != "" && header != "" && equal(cookie.Value, header)
}

func isChange(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func equal(left, right string) bool {
	return subtle.ConstantTimeCompare([]byte(left), []byte(right)) == 1
}
