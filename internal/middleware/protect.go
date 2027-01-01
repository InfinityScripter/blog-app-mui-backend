package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/response"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/settings"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/token"
)

// BotOwner finds the admin whose name the news bot uses.
type BotOwner interface {
	FindBotOwner(ctx context.Context) (*entities.Actor, error)
}

// DogsAdmin checks sessions of the booking site.
type DogsAdmin interface {
	VerifySession(token string) bool
}

// Options has everything that the policies need.
type Options struct {
	Tokens      token.Service
	Settings    settings.Service
	BotOwner    BotOwner
	DogsAdmin   DogsAdmin
	BotAPIToken string
	// MaxBodyBytes is the limit for operations without their own limit.
	MaxBodyBytes      int64
	TrustedProxyHops  int
	RateLimitsEnabled bool
	Responder         *response.Responder
	Logger            *zap.Logger
}

// Protector applies the policy of an operation before its handler.
type Protector struct {
	options Options
	limiter *limiter
}

// NewProtector creates the protector.
func NewProtector(options Options) *Protector {
	return &Protector{options: options, limiter: newLimiter()}
}

// For returns the middleware for all operations of one spec.
func (p *Protector) For(spec *openapi3.T) (func(http.Handler) http.Handler, error) {
	operations, err := readOperations(spec)
	if err != nil {
		return nil, err
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			item, ok := operations[operationKey(r, chi.RouteContext(r.Context()).RoutePattern())]
			if !ok {
				p.options.Responder.Error(w, r, apperr.NotFound(apperr.MessageNotFound))

				return
			}

			request, err := p.check(w, r, item)
			if err != nil {
				p.options.Responder.Error(w, r, err)

				return
			}

			next.ServeHTTP(w, request)
		})
	}, nil
}

// check runs the cheap refusals first: a flag, a limit, access and only then the query and the body.
func (p *Protector) check(w http.ResponseWriter, r *http.Request, item operation) (*http.Request, error) {
	policy := item.policy

	if policy.Feature != "" && !p.isEnabled(r.Context(), policy.Feature) {
		return nil, apperr.NotFound(apperr.MessageNotFound)
	}

	if err := p.limit(w, r, policy.RateLimit); err != nil {
		return nil, err
	}

	r, err := p.authenticate(r, policy)
	if err != nil {
		return nil, err
	}

	if err = validateQuery(r); err != nil {
		return nil, err
	}

	maxBody := p.options.MaxBodyBytes
	if policy.MaxBodyBytes > 0 {
		maxBody = policy.MaxBodyBytes
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBody)

	if err = validateBody(r, item.route); err != nil {
		return nil, err
	}

	return r, extendDeadline(w, policy.writeTimeout)
}

// extendDeadline gives a slow operation more time than the server gives to all others.
func extendDeadline(w http.ResponseWriter, timeout time.Duration) error {
	if timeout == 0 {
		return nil
	}

	if err := http.NewResponseController(w).SetWriteDeadline(time.Now().Add(timeout)); err != nil {
		return fmt.Errorf("extend the write deadline: %w", err)
	}

	return nil
}

// isEnabled treats an unreadable flag as switched off: collecting personal data by mistake is worse than a 404.
func (p *Protector) isEnabled(ctx context.Context, flag entities.Flag) bool {
	enabled, err := p.options.Settings.GetFlag(ctx, flag)
	if err != nil {
		p.options.Logger.Error("Cannot read a flag, the operation stays closed", zap.String("flag", string(flag)), zap.Error(err))

		return false
	}

	return enabled
}
