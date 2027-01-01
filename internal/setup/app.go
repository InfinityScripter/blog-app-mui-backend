// Package setup builds the service: it creates every component once and connects them.
package setup

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/middleware"
	auditrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/audit"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
	settingsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/settings"
	usersrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/users"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/response"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/botowner"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsadmin"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/mailer"
	settingsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/settings"
	tokenservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/token"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/translation"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/workers"
	"github.com/InfinityScripter/blog-app-mui-backend/migrations"
)

// App is the running service.
type App struct {
	config  *config.Config
	logger  *zap.Logger
	blogDB  *postgres.DB
	dogsDB  *postgres.DB
	workers *workers.Pool
	server  *http.Server
	// translation is cancelled before the server stops: a reader may wait for it longer than the shutdown lasts.
	translation translation.Service
	// background has the services that work after the response. The shutdown waits for them.
	background []waiter
}

type waiter interface {
	Wait()
}

// container has the components that several domains use. Each domain file adds its own handlers.
type container struct {
	config    *config.Config
	logger    *zap.Logger
	blogDB    *postgres.DB
	dogsDB    *postgres.DB
	router    chi.Router
	workers   *workers.Pool
	responder *response.Responder
	protector *middleware.Protector
	// specs are the mounted specs, the index page lists their operations.
	specs []*openapi3.T

	usersRepository    usersrepo.Repository
	settingsService    settingsservice.Service
	auditService       auditservice.Service
	tokenService       tokenservice.Service
	translationService translation.Service
	mailer             mailer.Service
	// dogsAdminService is here because the access check needs it before the routes exist.
	dogsAdminService dogsadmin.Service

	// background collects what the shutdown waits for.
	background []waiter
}

// operations is what the generated code gives for every spec.
type operations interface {
	Mount(
		router chi.Router,
		protect func(spec *openapi3.T) (func(http.Handler) http.Handler, error),
		onBadRequest func(w http.ResponseWriter, r *http.Request, err error),
		onError func(w http.ResponseWriter, r *http.Request, err error),
	) error
}

func (c *container) mount(handlers operations) error {
	protect := func(spec *openapi3.T) (func(http.Handler) http.Handler, error) {
		c.specs = append(c.specs, spec)

		return c.protector.For(spec)
	}

	return handlers.Mount(c.router, protect, c.responder.BadRequest, c.responder.Error)
}

// New connects to the databases, applies migrations and prepares the HTTP server.
func New(ctx context.Context, options *config.Config, logger *zap.Logger) (*App, error) {
	blogDB, err := postgres.New(ctx, options.BlogDatabase.URL, options.BlogDatabase.MaxConnections)
	if err != nil {
		return nil, fmt.Errorf("blog database: %w", err)
	}

	dogsDB, err := postgres.New(ctx, options.DogsDatabase.URL, options.DogsDatabase.MaxConnections)
	if err != nil {
		blogDB.Close()

		return nil, fmt.Errorf("dogs database: %w", err)
	}

	app := &App{config: options, logger: logger, blogDB: blogDB, dogsDB: dogsDB, workers: workers.New(logger)}

	if err = app.prepare(ctx); err != nil {
		app.closeDatabases()

		return nil, err
	}

	return app, nil
}

func (a *App) prepare(ctx context.Context) error {
	if err := a.blogDB.Migrate(ctx, migrations.Files, "blog_app", a.logger); err != nil {
		return err
	}

	// The booking site is a separate product. Without its database the blog still works.
	if err := a.dogsDB.Migrate(ctx, migrations.Files, "dogs_teacher", a.logger); err != nil {
		a.logger.Error("The booking database is not ready, its API will fail", zap.Error(err))
	}

	services := a.newContainer()
	a.translation = services.translationService

	for _, register := range services.domains() {
		if err := register(); err != nil {
			return fmt.Errorf("register routes: %w", err)
		}
	}

	// The audit goes last: the others may still write events.
	services.background = append(services.background, services.translationService, services.auditService)
	a.background = services.background

	a.server = &http.Server{
		Addr:              a.config.HTTPServer.ListenAddress,
		Handler:           services.router,
		ReadHeaderTimeout: a.config.HTTPServer.ReadHeaderTimeout.Std(),
		WriteTimeout:      a.config.HTTPServer.WriteTimeout.Std(),
	}

	return nil
}

func (a *App) newContainer() *container {
	c := &container{
		config:    a.config,
		logger:    a.logger,
		blogDB:    a.blogDB,
		dogsDB:    a.dogsDB,
		workers:   a.workers,
		responder: response.New(a.logger),

		usersRepository:    usersrepo.New(a.blogDB),
		settingsService:    settingsservice.New(settingsrepo.New(a.blogDB), a.config.Flags, a.config.FlagsCacheTTL.Std()),
		auditService:       auditservice.New(auditrepo.New(a.blogDB), a.logger),
		tokenService:       tokenservice.New(a.config.Auth.JWTSecret, a.config.Auth.AccessTTL.Std()),
		translationService: a.newTranslationService(),
		mailer:             mailer.New(a.config.Mailer),
		dogsAdminService:   dogsadmin.New(a.config.Dogs.AdminPassword, a.config.Dogs.AdminSessionSecret),
	}

	c.protector = middleware.NewProtector(middleware.Options{
		Tokens:            c.tokenService,
		Settings:          c.settingsService,
		BotOwner:          botowner.New(c.usersRepository, a.config.Auth.OwnerEmail),
		DogsAdmin:         c.dogsAdminService,
		BotAPIToken:       a.config.Auth.BotAPIToken,
		MaxBodyBytes:      a.config.HTTPServer.MaxBodyBytes,
		TrustedProxyHops:  a.config.HTTPServer.TrustedProxyHops,
		RateLimitsEnabled: a.config.HTTPServer.RateLimitsEnabled,
		Responder:         c.responder,
		Logger:            a.logger,
	})
	c.router = c.newRouter()

	return c
}

// Run serves requests until the context ends, then finishes the running ones.
func (a *App) Run(ctx context.Context) error {
	defer a.closeDatabases()

	background, stopWorkers := context.WithCancel(ctx)
	defer stopWorkers()

	a.workers.Start(background)

	failed := make(chan error, 1)

	go func() {
		a.logger.Info("The service is ready", zap.String("address", a.server.Addr))

		failed <- a.server.ListenAndServe()
	}()

	select {
	case err := <-failed:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
	}

	// The parent context is over, the shutdown needs its own time.
	timeout, cancel := context.WithTimeout(context.WithoutCancel(ctx), a.config.HTTPServer.ShutdownTimeout.Std())
	defer cancel()

	a.translation.Cancel()

	err := a.server.Shutdown(timeout)
	if errors.Is(err, context.DeadlineExceeded) {
		a.logger.Warn("Some requests did not finish in time")

		err = a.server.Close()
	}

	a.workers.Wait()

	for _, service := range a.background {
		service.Wait()
	}

	return err
}

func (a *App) closeDatabases() {
	a.blogDB.Close()
	a.dogsDB.Close()
}
