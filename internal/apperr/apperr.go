// Package apperr describes failures that the client is allowed to see.
package apperr

import (
	"net/http"
)

// Messages that several domains use.
const (
	MessageInternal         = "Internal server error"
	MessageMethodNotAllowed = "Method not allowed"
	MessageNotFound         = "Not found"
	MessageTooManyRequests  = "Too many requests, please try again later."
	MessageUnauthorized     = "Unauthorized"
)

// Error is a failure with an HTTP status and a text for the client.
// Any other error type reaches the client as a 500 without details.
type Error struct {
	Status  int
	Message string
	// Extra goes to the JSON body next to the message, for example {"requiresVerification": true}.
	Extra map[string]any
}

// Error implements error.
func (e *Error) Error() string {
	return e.Message
}

// New creates a failure with any status.
func New(status int, message string) *Error {
	return &Error{Status: status, Message: message}
}

// With returns a copy of the failure with one more field for the JSON body.
func (e *Error) With(key string, value any) *Error {
	extra := map[string]any{key: value}
	for name, old := range e.Extra {
		extra[name] = old
	}

	return &Error{Status: e.Status, Message: e.Message, Extra: extra}
}

// BadRequest creates a 400.
func BadRequest(message string) *Error { return New(http.StatusBadRequest, message) }

// Unauthorized creates a 401.
func Unauthorized(message string) *Error { return New(http.StatusUnauthorized, message) }

// Forbidden creates a 403.
func Forbidden(message string) *Error { return New(http.StatusForbidden, message) }

// NotFound creates a 404.
func NotFound(message string) *Error { return New(http.StatusNotFound, message) }

// Conflict creates a 409.
func Conflict(message string) *Error { return New(http.StatusConflict, message) }

// Unavailable creates a 503.
func Unavailable(message string) *Error { return New(http.StatusServiceUnavailable, message) }
