package postsearch

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

// openSearch answers with the prepared statuses and remembers the requests.
type openSearch struct {
	statuses map[string]int
	answer   string
	calls    []string
	bodies   map[string]string
}

func (o *openSearch) start(t *testing.T) Service {
	t.Helper()

	o.bodies = map[string]string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call := r.Method + " " + r.URL.String()
		body, _ := io.ReadAll(r.Body)

		o.calls = append(o.calls, call)
		o.bodies[call] = string(body)

		if status := o.statuses[call]; status != 0 {
			w.WriteHeader(status)
		}

		_, _ = w.Write([]byte(o.answer))
	}))
	t.Cleanup(server.Close)

	return New(server.URL, zap.NewNop())
}

func TestFindPosts(t *testing.T) {
	for name, test := range map[string]struct {
		query Query
		want  string
	}{
		"published posts by relevance": {
			query: Query{Text: "нейросети", Limit: 50},
			want: `{
				"size": 50, "_source": false,
				"query": {"bool": {
					"must": [{"multi_match": {
						"query": "нейросети",
						"fields": ["title^3", "title.en^3", "content", "content.en"],
						"fuzziness": "AUTO"
					}}],
					"filter": [{"term": {"published": true}}]
				}},
				"sort": ["_score", {"createdAt": {"order": "desc"}}]
			}`,
		},
		"all posts of an author, the newest first": {
			query: Query{AuthorID: "author-1", Limit: 10},
			want: `{
				"size": 10, "_source": false,
				"query": {"bool": {"filter": [{"term": {"authorId": "author-1"}}]}},
				"sort": [{"createdAt": {"order": "desc"}}]
			}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			server := &openSearch{answer: `{"hits": {"hits": [{"_id": "b"}, {"_id": "a"}]}}`}

			ids, err := server.start(t).FindPosts(t.Context(), test.query)

			require.NoError(t, err)
			require.Equal(t, []string{"b", "a"}, ids)
			require.JSONEq(t, test.want, server.bodies["POST /posts/_search"])
		})
	}
}

func TestIndexPost(t *testing.T) {
	// arrange
	const save = "PUT /posts/_doc/a%2Fb?refresh=wait_for"

	server := &openSearch{statuses: map[string]int{"HEAD /posts": http.StatusNotFound}}
	service := server.start(t)
	post := entities.Post{
		ID: "a/b", Title: "Title", Content: "<p>a \n <b>b</b></p>", Tags: []string{"ai"},
		Publish: entities.PublishPublished, UserID: "author-1", CreatedAt: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
	}

	// act
	service.IndexPost(t.Context(), post)
	service.IndexPost(t.Context(), post)

	// assert: the index is created once
	require.Equal(t, []string{"HEAD /posts", "PUT /posts", save, save}, server.calls)
	require.JSONEq(t, `{
		"title": "Title", "content": "a b", "tags": ["ai"], "lang": "ru", "published": true,
		"authorId": "author-1", "createdAt": "2026-12-01T10:00:00Z"
	}`, server.bodies[save])

	var index struct {
		Mappings struct {
			Properties map[string]struct{ Type string }
		}
	}

	require.NoError(t, json.Unmarshal([]byte(server.bodies["PUT /posts"]), &index))
	require.Equal(t, "keyword", index.Mappings.Properties["authorId"].Type)
}

func TestReindex(t *testing.T) {
	server := &openSearch{statuses: map[string]int{"DELETE /posts": http.StatusNotFound}}

	err := server.start(t).Reindex(t.Context(), []entities.Post{{ID: "a"}, {ID: "b"}})

	require.NoError(t, err)
	require.Equal(t, []string{
		"DELETE /posts", "PUT /posts", "PUT /posts/_doc/a", "PUT /posts/_doc/b", "POST /posts/_refresh",
	}, server.calls)
}

func TestReindexStopsOnAFailure(t *testing.T) {
	server := &openSearch{statuses: map[string]int{"PUT /posts/_doc/a": http.StatusBadRequest}}

	err := server.start(t).Reindex(t.Context(), []entities.Post{{ID: "a"}, {ID: "b"}})

	require.ErrorContains(t, err, "index post a")
}

func TestWithoutAddress(t *testing.T) {
	service := New("", zap.NewNop())

	_, err := service.FindPosts(t.Context(), Query{})
	require.ErrorIs(t, err, ErrDisabled)
	require.ErrorIs(t, service.Reindex(t.Context(), nil), ErrDisabled)
	require.NotPanics(t, func() {
		service.IndexPost(t.Context(), entities.Post{})
		service.RemovePost(t.Context(), "a")
	})
}
