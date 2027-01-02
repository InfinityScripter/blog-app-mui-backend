package setup

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/handlers/index"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/middleware"
	"github.com/InfinityScripter/blog-app-mui-backend/public"
)

const (
	compressionLevel = 5
	pingTimeout      = 2 * time.Second
	assetsCache      = "public, max-age=86400, stale-while-revalidate=604800"
)

// newRouter creates the router with the middlewares that every request passes.
func (c *container) newRouter() chi.Router {
	router := chi.NewRouter()

	router.Use(
		middleware.Context(c.config.HTTPServer.SecureCookies),
		middleware.Log(c.logger),
		middleware.Recover(c.logger, c.responder),
		middleware.CORS(c.config.HTTPServer, c.responder),
		middleware.ValidText(c.responder),
		chimiddleware.StripSlashes,
		chimiddleware.Compress(compressionLevel, "application/json", "text/html"),
	)
	router.NotFound(func(w http.ResponseWriter, r *http.Request) {
		c.responder.Error(w, r, apperr.NotFound(apperr.MessageNotFound))
	})
	router.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		c.responder.Error(w, r, apperr.New(http.StatusMethodNotAllowed, apperr.MessageMethodNotAllowed))
	})

	return router
}

// registerSystem adds routes that have no spec: the index page, the health check and bundled pictures.
func (c *container) registerSystem() error {
	// The other domains add their specs later, so the page is drawn on the first request.
	page := sync.OnceValues(func() ([]byte, error) { return index.Render(c.specs) })

	showPage := func(w http.ResponseWriter, r *http.Request) {
		body, err := page()
		if err != nil {
			c.responder.Error(w, r, err)

			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}

	c.router.Get("/", showPage)
	// Monitors ask for the headers only.
	c.router.Head("/", showPage)

	c.router.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), pingTimeout)
		defer cancel()

		if err := c.blogDB.Ping(ctx); err != nil {
			c.responder.Error(w, r, apperr.Unavailable("The database does not answer"))

			return
		}

		c.responder.JSON(w, http.StatusOK, map[string]any{"success": true})
	})

	files := http.FileServerFS(public.Files)

	c.router.Get("/assets/*", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", assetsCache)
		files.ServeHTTP(w, r)
	})

	return nil
}
