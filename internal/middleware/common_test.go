package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
)

// Sessions and the audit log save these headers, and PostgreSQL takes only UTF-8.
func TestContextCleansHeaders(t *testing.T) {
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	request.Header.Set("User-Agent", "Caf\xe9 browser")
	request.Header.Set("X-Forwarded-For", "\xe9, 10.0.0.1")

	var meta requestctx.Meta

	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { meta = requestctx.GetMeta(r.Context()) })
	Context(false)(next).ServeHTTP(httptest.NewRecorder(), request)

	require.Equal(t, "Caf\uFFFD browser", meta.UserAgent)
	require.Equal(t, "\uFFFD", meta.IP)
}
