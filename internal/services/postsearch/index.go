package postsearch

import (
	"regexp"
	"strings"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const (
	indexPath    = "/posts"
	documentPath = indexPath + "/_doc/"
)

var htmlTag = regexp.MustCompile(`<[^>]*>`)

// document is what the index knows about a post.
type document struct {
	Title     string        `json:"title"`
	Content   string        `json:"content"`
	Tags      []string      `json:"tags"`
	Lang      entities.Lang `json:"lang"`
	Published bool          `json:"published"`
	AuthorID  string        `json:"authorId"`
	CreatedAt time.Time     `json:"createdAt"`
}

func newDocument(post entities.Post) document {
	return document{
		Title:     post.Title,
		Content:   strings.Join(strings.Fields(htmlTag.ReplaceAllString(post.Content, " ")), " "),
		Tags:      post.Tags,
		Lang:      entities.LangRU,
		Published: post.Publish == entities.PublishPublished,
		AuthorID:  post.UserID,
		CreatedAt: post.CreatedAt,
	}
}

// newIndex describes the fields. Each text is stored twice, with Russian and with English word forms.
func newIndex() map[string]any {
	text := map[string]any{
		"type":     "text",
		"analyzer": "russian",
		"fields":   map[string]any{"en": map[string]any{"type": "text", "analyzer": "english"}},
	}
	field := func(name string) map[string]any { return map[string]any{"type": name} }

	return map[string]any{
		"settings": map[string]any{"index": map[string]any{"number_of_shards": 1, "number_of_replicas": 0}},
		"mappings": map[string]any{"properties": map[string]any{
			"title":     text,
			"content":   text,
			"tags":      field("keyword"),
			"lang":      field("keyword"),
			"published": field("boolean"),
			"authorId":  field("keyword"),
			"createdAt": field("date"),
		}},
	}
}

func newSearch(query Query) map[string]any {
	scope := map[string]any{"published": true}
	if query.AuthorID != "" {
		scope = map[string]any{"authorId": query.AuthorID}
	}

	newestFirst := map[string]any{"createdAt": map[string]any{"order": "desc"}}
	conditions := map[string]any{"filter": []any{map[string]any{"term": scope}}}
	order := []any{newestFirst}

	if query.Text != "" {
		conditions["must"] = []any{map[string]any{"multi_match": map[string]any{
			"query":     query.Text,
			"fields":    []string{"title^3", "title.en^3", "content", "content.en"},
			"fuzziness": "AUTO",
		}}}
		order = []any{"_score", newestFirst}
	}

	return map[string]any{
		"size":    query.Limit,
		"_source": false,
		"query":   map[string]any{"bool": conditions},
		"sort":    order,
	}
}
