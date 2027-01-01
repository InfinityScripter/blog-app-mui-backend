package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/response"
	settingsmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/services/settings/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/token"
)

const testSpec = `
openapi: 3.0.3
info: {title: test, version: 1.0.0}
paths:
  /public:
    get: {x-middlewares: {auth: none}, responses: {default: {description: any}}}
  /session:
    post: {x-middlewares: {auth: none, csrf: true}, responses: {default: {description: any}}}
  /optional:
    get: {x-middlewares: {auth: optional}, responses: {default: {description: any}}}
  /user:
    get: {x-middlewares: {auth: user}, responses: {default: {description: any}}}
    post: {x-middlewares: {auth: user}, responses: {default: {description: any}}}
  /admin/{id}:
    get: {x-middlewares: {auth: admin}, responses: {default: {description: any}}}
  /people-only:
    get: {x-middlewares: {auth: admin, reject-service-token: true}, responses: {default: {description: any}}}
  /dogs:
    get: {x-middlewares: {auth: dogs-admin}, responses: {default: {description: any}}}
  /feature:
    get: {x-middlewares: {auth: none, feature: pdCollection}, responses: {default: {description: any}}}
  /limited:
    get: {x-middlewares: {auth: none, rate-limit: {name: limited, requests: 2, window: 1m}}, responses: {default: {description: any}}}
  /body:
    post:
      x-middlewares: {auth: none, max-body-bytes: 64}
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [email]
              properties:
                email: {type: string, minLength: 3, x-error-message: E-mail is too short}
      responses: {default: {description: any}}
`

type stubOwner struct{}

func (stubOwner) FindBotOwner(context.Context) (*entities.Actor, error) {
	return &entities.Actor{ID: "owner", Role: entities.RoleAdmin, IsService: true}, nil
}

type stubDogs struct{}

func (stubDogs) VerifySession(token string) bool { return token == "dogs-session" }

type fixture struct {
	router   http.Handler
	tokens   token.Service
	settings *settingsmocks.MockService
}

// newFixture answers every allowed request with the id of the actor.
func newFixture(t *testing.T) fixture {
	t.Helper()

	spec, err := openapi3.NewLoader().LoadFromData([]byte(testSpec))
	require.NoError(t, err)

	result := fixture{
		tokens:   token.New("secret", time.Hour),
		settings: settingsmocks.NewMockService(gomock.NewController(t)),
	}

	protector := NewProtector(Options{
		Tokens:            result.tokens,
		Settings:          result.settings,
		BotOwner:          stubOwner{},
		DogsAdmin:         stubDogs{},
		BotAPIToken:       "bot-token",
		MaxBodyBytes:      1024,
		TrustedProxyHops:  1,
		RateLimitsEnabled: true,
		Responder:         response.New(zap.NewNop()),
		Logger:            zap.NewNop(),
	})

	protect, err := protector.For(spec)
	require.NoError(t, err)

	router := chi.NewRouter()
	handler := protect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if actor := requestctx.Actor(r.Context()); actor != nil {
			_, _ = w.Write([]byte(actor.ID))
		}
	}))

	for path, item := range spec.Paths.Map() {
		for method := range item.Operations() {
			router.Method(method, path, handler)
		}
	}

	result.router = router

	return result
}

func (f fixture) send(request *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	f.router.ServeHTTP(recorder, request)

	return recorder
}

func TestProtectorAccess(t *testing.T) {
	setup := newFixture(t)

	sign := func(role entities.Role) string {
		signed, err := setup.tokens.SignAccess(string(role)+"-1", role)
		require.NoError(t, err)

		return signed
	}

	bearer := func(value string) http.Header { return http.Header{"Authorization": {"Bearer " + value}} }
	cookie := func(value string) http.Header { return http.Header{"Cookie": {AccessCookie + "=" + value}} }
	withCSRF := func(cookieToken, headerToken string) http.Header {
		return http.Header{
			"Cookie":   {AccessCookie + "=" + sign(entities.RoleUser) + "; " + CSRFCookie + "=" + cookieToken},
			CSRFHeader: {headerToken},
		}
	}

	cases := []struct {
		name         string
		method, path string
		header       http.Header
		status       int
		actor        string
	}{
		{name: "public", path: "/public", status: 200},
		{name: "public ignores a broken token", path: "/public", header: bearer("broken"), status: 200},
		{name: "session without cookies", method: http.MethodPost, path: "/session", status: 403},
		{name: "session with a wrong csrf", method: http.MethodPost, path: "/session", header: withCSRF("one", "two"), status: 403},
		{name: "session with a csrf", method: http.MethodPost, path: "/session", header: withCSRF("one", "one"), status: 200},
		{name: "session with a bearer", method: http.MethodPost, path: "/session", header: bearer("any"), status: 200},
		{name: "optional without a token", path: "/optional", status: 200},
		{name: "optional with a broken token", path: "/optional", header: bearer("broken"), status: 200},
		{name: "optional with a cookie", path: "/optional", header: cookie(sign(entities.RoleUser)), status: 200, actor: "user-1"},
		{name: "user without a token", path: "/user", status: 401},
		{name: "user with a broken token", path: "/user", header: bearer("broken"), status: 401},
		{name: "user with a bearer", path: "/user", header: bearer(sign(entities.RoleUser)), status: 200, actor: "user-1"},
		{name: "user with a cookie", path: "/user", header: cookie(sign(entities.RoleUser)), status: 200, actor: "user-1"},
		{
			name:   "change with a cookie needs csrf",
			method: http.MethodPost,
			path:   "/user",
			header: cookie(sign(entities.RoleUser)),
			status: 403,
		},
		{name: "change with a wrong csrf", method: http.MethodPost, path: "/user", header: withCSRF("one", "two"), status: 403},
		{name: "change with an empty csrf", method: http.MethodPost, path: "/user", header: withCSRF("", ""), status: 403},
		{name: "change with a csrf", method: http.MethodPost, path: "/user", header: withCSRF("one", "one"), status: 200, actor: "user-1"},
		{
			name:   "change with a bearer",
			method: http.MethodPost,
			path:   "/user",
			header: bearer(sign(entities.RoleUser)),
			status: 200,
			actor:  "user-1",
		},
		{name: "admin for a user", path: "/admin/7", header: bearer(sign(entities.RoleUser)), status: 403},
		{name: "admin for an admin", path: "/admin/7", header: bearer(sign(entities.RoleAdmin)), status: 200, actor: "admin-1"},
		{name: "admin for the bot", path: "/admin/7", header: bearer("bot-token"), status: 200, actor: "owner"},
		{name: "people only for the bot", path: "/people-only", header: bearer("bot-token"), status: 403},
		{name: "people only for an admin", path: "/people-only", header: bearer(sign(entities.RoleAdmin)), status: 200, actor: "admin-1"},
		{name: "dogs for a blog admin", path: "/dogs", header: bearer(sign(entities.RoleAdmin)), status: 401},
		{name: "dogs for the bot", path: "/dogs", header: bearer("bot-token"), status: 401},
		{name: "dogs with a session", path: "/dogs", header: bearer("dogs-session"), status: 200},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.path, nil)
			if tc.method != "" {
				request.Method = tc.method
			}

			for name, values := range tc.header {
				request.Header.Set(name, values[0])
			}

			recorder := setup.send(request)

			require.Equal(t, tc.status, recorder.Code, recorder.Body)

			if tc.status == http.StatusOK {
				require.Equal(t, tc.actor, recorder.Body.String())
			}
		})
	}
}

func TestProtectorFeatureIsClosedWhenFlagIsOffOrUnknown(t *testing.T) {
	setup := newFixture(t)
	get := func() int {
		return setup.send(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/feature", nil)).Code
	}

	gomock.InOrder(
		setup.settings.EXPECT().GetFlag(gomock.Any(), entities.FlagPdCollection).Return(true, nil),
		setup.settings.EXPECT().GetFlag(gomock.Any(), entities.FlagPdCollection).Return(false, nil),
		setup.settings.EXPECT().GetFlag(gomock.Any(), entities.FlagPdCollection).Return(true, context.DeadlineExceeded),
	)

	require.Equal(t, http.StatusOK, get())
	require.Equal(t, http.StatusNotFound, get())
	require.Equal(t, http.StatusNotFound, get())
}

func TestProtectorRateLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setup := newFixture(t)
		get := func(chain string) *httptest.ResponseRecorder {
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/limited", nil)
			request.Header.Set("X-Forwarded-For", chain)

			return setup.send(request)
		}

		require.Equal(t, http.StatusOK, get("203.0.113.1").Code)
		// A forged address on the left does not open a new counter.
		require.Equal(t, http.StatusOK, get("198.51.100.9, 203.0.113.1").Code)

		refused := get("198.51.100.10, 203.0.113.1")
		require.Equal(t, http.StatusTooManyRequests, refused.Code)
		require.Equal(t, "60", refused.Header().Get("Retry-After"))

		require.Equal(t, http.StatusOK, get("203.0.113.2").Code)

		time.Sleep(time.Minute)
		require.Equal(t, http.StatusOK, get("203.0.113.1").Code)
	})
}

func TestProtectorValidatesBody(t *testing.T) {
	setup := newFixture(t)

	cases := []struct {
		name, body string
		status     int
		message    string
	}{
		{name: "fits", body: `{"email":"a@b"}`, status: 200},
		{name: "missing field", body: `{}`, status: 400, message: `email: property \"email\" is missing`},
		{name: "own text", body: `{"email":"a"}`, status: 400, message: "email: E-mail is too short"},
		{name: "wrong type", body: `{"email":1}`, status: 400, message: "email: value must be a string"},
		{name: "null", body: `{"email":null}`, status: 400, message: "email: Value is not nullable"},
		{name: "broken json", body: `{`, status: 400, message: "Invalid request body"},
		{name: "empty", body: ``, status: 400, message: "Invalid request body"},
		{name: "too large", body: `{"email":"` + strings.Repeat("a", 100) + `"}`, status: 413, message: "Request body is too large"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := setup.send(httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/body", strings.NewReader(tc.body)))

			require.Equal(t, tc.status, recorder.Code, recorder.Body)
			require.Contains(t, recorder.Body.String(), tc.message)
		})
	}
}

func TestProtectorRefusesBrokenQuery(t *testing.T) {
	setup := newFixture(t)

	for query, status := range map[string]int{"from=2026-07&q=%D1%8F": 200, "from=%zz": 400, "q=100%": 400} {
		recorder := setup.send(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/public?"+query, nil))
		require.Equal(t, status, recorder.Code, query)
	}
}

func TestReadOperationsNeedsAuth(t *testing.T) {
	spec, err := openapi3.NewLoader().LoadFromData([]byte(`
openapi: 3.0.3
info: {title: test, version: 1.0.0}
paths:
  /forgotten:
    get: {responses: {default: {description: any}}}
`))
	require.NoError(t, err)

	_, err = readOperations(spec)
	require.ErrorContains(t, err, "GET /forgotten")
}
