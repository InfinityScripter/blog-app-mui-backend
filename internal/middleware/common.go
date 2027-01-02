package middleware

import (
	"errors"
	"net/http"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/response"
)

// Context puts the facts about the request into the context.
func Context(secureCookies bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := requestctx.WithMeta(r.Context(), requestctx.Meta{
				RequestID: uuid.NewString(),
				IP:        validText(ClientIP(r)),
				UserAgent: validText(r.UserAgent()),
				Secure:    secureCookies || r.Header.Get("X-Forwarded-Proto") == "https",
			})

			next.ServeHTTP(w, r.WithContext(requestctx.WithHTTP(ctx, w.Header(), r)))
		})
	}
}

// Log writes one line per request. It never writes bodies, cookies or query strings: they hold tokens and e-mails.
func Log(logger *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			recorder := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)

			next.ServeHTTP(recorder, r)

			level := zap.InfoLevel
			if recorder.Status() >= http.StatusInternalServerError {
				level = zap.ErrorLevel
			}

			logger.Log(level, "Request",
				zap.String("method", r.Method),
				zap.String("route", chi.RouteContext(r.Context()).RoutePattern()),
				zap.Int("status", recorder.Status()),
				zap.Int("bytes", recorder.BytesWritten()),
				zap.Duration("duration", time.Since(start)),
				zap.String("request_id", requestctx.GetMeta(r.Context()).RequestID),
			)
		})
	}
}

// Recover turns a panic into a 500.
func Recover(logger *zap.Logger, responder *response.Responder) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				reason := recover()
				if reason == nil {
					return
				}

				if err, ok := reason.(error); ok && errors.Is(err, http.ErrAbortHandler) {
					panic(reason)
				}

				logger.Error("Panic in a handler", zap.Any("reason", reason), zap.ByteString("stack", debug.Stack()))
				responder.Error(w, r, errPanic)
			}()

			next.ServeHTTP(w, r)
		})
	}
}

// CORS lets the listed sites call the API with cookies. Any other origin gets no permission.
func CORS(options config.HTTPServer, responder *response.Responder) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := w.Header()
			header.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			header.Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-CSRF-Token")
			header.Add("Vary", "Origin")

			if origin := r.Header.Get("Origin"); isAllowedOrigin(options, origin) {
				header.Set("Access-Control-Allow-Origin", origin)
				header.Set("Access-Control-Allow-Credentials", "true")
			}

			if r.Method == http.MethodOptions {
				responder.JSON(w, http.StatusOK, struct{}{})

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func isAllowedOrigin(options config.HTTPServer, origin string) bool {
	if origin == "" {
		return false
	}

	return slices.Contains(options.AllowedOrigins, origin) ||
		localOrigin.MatchString(origin) ||
		slices.ContainsFunc(options.AllowedOriginSuffixes, func(suffix string) bool {
			return strings.HasPrefix(origin, "https://") && strings.HasSuffix(origin, suffix)
		})
}
