package index

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/require"
)

func TestRender(t *testing.T) {
	spec, err := openapi3.NewLoader().LoadFromData([]byte(`
openapi: 3.0.3
info: {title: Posts, description: All <posts>., version: 1.0.0}
paths:
  /b:
    post: {summary: Create., x-middlewares: {auth: user}, responses: {}}
    get: {summary: Read., x-middlewares: {auth: none}, responses: {}}
  /a:
    get: {summary: First., x-middlewares: {auth: admin}, responses: {}}
`))
	require.NoError(t, err)

	page, err := Render([]*openapi3.T{spec})

	require.NoError(t, err)
	require.Contains(t, string(page), "All &lt;posts&gt;.")
	require.Regexp(t, `(?s)GET</span> <code>/a</code> <span class="access">admin`+
		`.*GET</span> <code>/b</code> <span class="access">none</span><br><span class="note">Read\.`+
		`.*POST</span> <code>/b</code> <span class="access">user`, string(page))
}
