package middleware

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
)

// messageExtension replaces the standard text about a wrong field. The spec puts it next to the schema.
const messageExtension = "x-error-message"

// validateQuery refuses a query string that Go cannot read. Handlers would not see the broken parameter and
// would answer as if the client did not send it.
func validateQuery(r *http.Request) error {
	if _, err := url.ParseQuery(r.URL.RawQuery); err != nil {
		return apperr.BadRequest("Invalid query")
	}

	return nil
}

// validateBody compares a JSON body with the spec. Other bodies are checked by their handlers.
func validateBody(r *http.Request, route *routers.Route) error {
	if route.Operation.RequestBody == nil {
		return nil
	}

	body := route.Operation.RequestBody.Value
	if body.Content.Get("application/json") == nil {
		return nil
	}

	// Some clients forget the content type. The API has always read such bodies as JSON.
	if r.Header.Get("Content-Type") == "" {
		r.Header.Set("Content-Type", "application/json")
	}

	err := openapi3filter.ValidateRequestBody(r.Context(), &openapi3filter.RequestValidationInput{
		Request: r,
		Route:   route,
		Options: &openapi3filter.Options{KeepValidatedValue: true},
	}, body)
	if err == nil {
		return nil
	}

	if tooLarge, ok := errors.AsType[*http.MaxBytesError](err); ok {
		_ = tooLarge

		return apperr.New(http.StatusRequestEntityTooLarge, "Request body is too large")
	}

	if schemaError, ok := errors.AsType[*openapi3.SchemaError](err); ok {
		return apperr.BadRequest(describe(schemaError))
	}

	return apperr.BadRequest("Invalid request body")
}

// describe returns "field.path: reason".
func describe(err *openapi3.SchemaError) string {
	text, ok := err.Schema.Extensions[messageExtension].(string)
	// The text explains a rule about the value. It makes no sense for a missing field or for a value of another type.
	if ok && !slices.Contains([]string{"required", "type", "nullable"}, err.SchemaField) {
		return prefix(err.JSONPointer()) + text
	}

	return prefix(err.JSONPointer()) + err.Reason
}

func prefix(path []string) string {
	if len(path) == 0 {
		return ""
	}

	return strings.Join(path, ".") + ": "
}
