package middleware

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/response"
)

const (
	zeroByte          = "\x00"
	replacementSymbol = "\uFFFD"
)

// ValidText protects queries of the database: PostgreSQL fails on a text with a zero byte or broken UTF-8.
// A broken path is refused. Broken symbols of a query string are replaced, so a search with them finds nothing.
func ValidText(responder *response.Responder) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != validText(r.URL.Path) {
				responder.Error(w, r, apperr.BadRequest("Invalid path"))

				return
			}

			r.URL.RawQuery = validQuery(r.URL)

			next.ServeHTTP(w, r)
		})
	}
}

// validQuery keeps a good query string byte for byte.
func validQuery(address *url.URL) string {
	values := address.Query()
	changed := false

	for _, list := range values {
		for i, value := range list {
			list[i] = validText(value)
			changed = changed || list[i] != value
		}
	}

	if !changed {
		return address.RawQuery
	}

	return values.Encode()
}

// validText replaces what PostgreSQL refuses to save. Paths, queries and headers may have it.
func validText(text string) string {
	return strings.ReplaceAll(strings.ToValidUTF8(text, replacementSymbol), zeroByte, replacementSymbol)
}
