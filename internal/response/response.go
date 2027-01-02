// Package response writes the JSON that does not come from a handler: failures, unknown paths, preflight answers.
package response

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
)

// Responder turns errors into {"success": false, "message": "..."}.
type Responder struct {
	logger *zap.Logger
}

// New creates the responder.
func New(logger *zap.Logger) *Responder {
	return &Responder{logger: logger}
}

// Error answers with the status of an apperr.Error. Any other error is a 500, its text goes only to the log.
func (r *Responder) Error(w http.ResponseWriter, request *http.Request, err error) {
	known, ok := errors.AsType[*apperr.Error](err)
	if !ok {
		r.logger.Error("Request failed",
			zap.String("method", request.Method),
			zap.String("route", route(request)),
			zap.String("request_id", requestctx.GetMeta(request.Context()).RequestID),
			zap.Error(err),
		)

		known = apperr.New(http.StatusInternalServerError, apperr.MessageInternal)
	}

	body := map[string]any{"success": false, "message": known.Message}
	for key, value := range known.Extra {
		body[key] = value
	}

	r.JSON(w, known.Status, body)
}

// BadRequest answers to a request that does not fit the spec.
func (r *Responder) BadRequest(w http.ResponseWriter, request *http.Request, err error) {
	if tooLarge, ok := errors.AsType[*http.MaxBytesError](err); ok {
		r.Error(w, request, apperr.New(http.StatusRequestEntityTooLarge, "Request body is too large").With("limit", tooLarge.Limit))

		return
	}

	r.logger.Debug("Bad request", zap.String("route", route(request)), zap.Error(err))
	r.Error(w, request, apperr.BadRequest("Invalid request"))
}

// JSON writes any value.
func (r *Responder) JSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(body); err != nil {
		r.logger.Debug("The client left before the answer", zap.Error(err))
	}
}

// route is the path from the spec. The real path may have the token of a person.
func route(request *http.Request) string {
	return chi.RouteContext(request.Context()).RoutePattern()
}
