// Package requestctx keeps facts about the current HTTP request in the context.
package requestctx

import (
	"context"
	"net/http"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

type key int

const (
	keyActor key = iota
	keyMeta
	keyHeader
	keyRequest
)

// Meta describes where the request came from.
type Meta struct {
	RequestID string
	// IP is for the audit log and for messages. A client can forge it, so never check access by it.
	IP        string
	UserAgent string
	// Secure is true when the browser used HTTPS.
	Secure bool
}

// WithActor saves who sends the request.
func WithActor(ctx context.Context, actor *entities.Actor) context.Context {
	return context.WithValue(ctx, keyActor, actor)
}

// Actor returns who sends the request, or nil for an anonymous visitor.
func Actor(ctx context.Context) *entities.Actor {
	actor, _ := ctx.Value(keyActor).(*entities.Actor)

	return actor
}

// WithMeta saves the facts about the request.
func WithMeta(ctx context.Context, meta Meta) context.Context {
	return context.WithValue(ctx, keyMeta, meta)
}

// GetMeta returns the facts about the request.
func GetMeta(ctx context.Context) Meta {
	meta, _ := ctx.Value(keyMeta).(Meta)

	return meta
}

// WithHTTP saves the raw request and the headers of the response.
func WithHTTP(ctx context.Context, header http.Header, request *http.Request) context.Context {
	return context.WithValue(context.WithValue(ctx, keyHeader, header), keyRequest, request)
}

// Header returns the headers of the response. Handlers use it for Set-Cookie and for caching.
func Header(ctx context.Context) http.Header {
	if header, ok := ctx.Value(keyHeader).(http.Header); ok {
		return header
	}

	return http.Header{}
}

// Cookie returns the value of a request cookie, or an empty string.
func Cookie(ctx context.Context, name string) string {
	request, ok := ctx.Value(keyRequest).(*http.Request)
	if !ok {
		return ""
	}

	cookie, err := request.Cookie(name)
	if err != nil {
		return ""
	}

	return cookie.Value
}
