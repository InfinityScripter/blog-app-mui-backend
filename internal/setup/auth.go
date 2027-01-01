package setup

import (
	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/oauth"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/auth"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/handlers/auth"
	consentsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/consents"
	sessionsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/sessions"
	accountservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/account"
	authservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/auth"
	oauthservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/oauth"
	sessionservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/session"
)

func (c *container) registerAuth() error {
	refreshTTL := c.config.Auth.RefreshTTL.Std()
	sessionService := sessionservice.New(sessionsrepo.New(c.blogDB), c.usersRepository, c.tokenService, refreshTTL)
	authService := authservice.New(c.usersRepository, sessionService, c.mailer, c.workers, c.config.URLs.Frontend)
	accountService := accountservice.New(c.usersRepository)

	oauthService, err := oauthservice.New(oauthservice.Dependencies{
		Clients: map[entities.OAuthProvider]oauth.Client{
			entities.OAuthGoogle: oauth.NewGoogle(c.config.Clients.GoogleOAuth),
			entities.OAuthYandex: oauth.NewYandex(c.config.Clients.YandexOAuth),
		},
		Users:      c.usersRepository,
		Consents:   consentsrepo.New(c.blogDB),
		Sessions:   sessionService,
		Transactor: c.blogDB,
		Secret:     c.config.Auth.JWTSecret,
	})
	if err != nil {
		return err
	}

	cookies := auth.NewCookies(c.config.HTTPServer.CookieDomain, refreshTTL)
	callback := auth.NewCallback(oauthService, cookies, c.config.URLs.Frontend, c.logger)

	return c.mount(api.Handlers{
		AuthSignUpPostHandler:             auth.NewAuthSignUpPostHandler(authService, c.auditService),
		AuthVerifyPostHandler:             auth.NewAuthVerifyPostHandler(authService, c.auditService),
		AuthResendVerificationPostHandler: auth.NewAuthResendVerificationPostHandler(authService),
		AuthResetPasswordPostHandler:      auth.NewAuthResetPasswordPostHandler(authService),
		AuthUpdatePasswordPostHandler:     auth.NewAuthUpdatePasswordPostHandler(authService, c.auditService),
		AuthSignInPostHandler:             auth.NewAuthSignInPostHandler(authService, c.auditService, cookies),
		AuthMeGetHandler:                  auth.NewAuthMeGetHandler(accountService),
		AuthRefreshPostHandler:            auth.NewAuthRefreshPostHandler(sessionService, cookies),
		AuthSignOutPostHandler:            auth.NewAuthSignOutPostHandler(sessionService, cookies),
		AuthSignOutAllPostHandler:         auth.NewAuthSignOutAllPostHandler(sessionService, cookies),
		AuthGoogleGetHandler:              auth.NewAuthGoogleGetHandler(oauthService, cookies),
		AuthGoogleCallbackGetHandler:      auth.NewAuthGoogleCallbackGetHandler(callback),
		AuthYandexGetHandler:              auth.NewAuthYandexGetHandler(oauthService, cookies),
		AuthYandexCallbackGetHandler:      auth.NewAuthYandexCallbackGetHandler(callback),
		AuthOauthConsentPostHandler:       auth.NewAuthOauthConsentPostHandler(oauthService, c.auditService, cookies),
	})
}
