package posts

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
)

func TestPatchKeepsAbsentAndNullApart(t *testing.T) {
	for body, want := range map[string]*[]string{
		`{}`:                   nil,
		`{"tags": null}`:       {},
		`{"tags": []}`:         {},
		`{"tags": ["a", "b"]}`: {"a", "b"},
		`{"tags": "a, b"}`:     {"a", "b"},
		`{"tags": ""}`:         {""},
	} {
		var request api.EditPostRequest

		require.NoError(t, json.Unmarshal([]byte(body), &request))

		patch, err := newPatch(request)
		require.NoError(t, err)
		require.Equal(t, want, patch.Tags, body)
		require.Equal(t, body != `{}`, len(fieldNames(request)) == 1, body)
	}
}

func TestPatchNeverRemovesCover(t *testing.T) {
	for body, want := range map[string]*string{
		`{}`:                                  nil,
		`{"coverUrl": null}`:                  nil,
		`{"coverUrl": " "}`:                   nil,
		`{"coverUrl": {}}`:                    nil,
		`{"coverUrl": {"path": ""}}`:          nil,
		`{"coverUrl": {"path": "/file/1"}}`:   new("/file/1"),
		`{"coverUrl": "https://example.com"}`: new("https://example.com"),
	} {
		var request api.EditPostRequest

		require.NoError(t, json.Unmarshal([]byte(body), &request))

		patch, err := newPatch(request)
		require.NoError(t, err)
		require.Equal(t, want, patch.CoverURL, body)
	}
}
