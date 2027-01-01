// Package postsearch keeps posts in OpenSearch and finds them by title and content.
package postsearch

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/rest"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const timeout = 10 * time.Second

// ErrDisabled means that there is no address of OpenSearch.
var ErrDisabled = errors.New("OPENSEARCH_URL is not set")

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service is the search index. PostgreSQL has the truth, so a failed change of the index goes only to the log.
type Service interface {
	// FindPosts returns ids, the best match first. On any error the caller searches in PostgreSQL.
	FindPosts(ctx context.Context, query Query) ([]string, error)
	IndexPost(ctx context.Context, post entities.Post)
	RemovePost(ctx context.Context, id string)
	// Reindex builds the index again. During the work search finds only a part of the posts.
	Reindex(ctx context.Context, posts []entities.Post) error
}

// Query is what to find.
type Query struct {
	// Text may be empty, then the newest posts come first.
	Text string
	// AuthorID searches posts of one author with drafts. Without it only published posts are found.
	AuthorID string
	Limit    int
}

type searchAnswer struct {
	Hits struct {
		Hits []struct {
			ID string `json:"_id"`
		} `json:"hits"`
	} `json:"hits"`
}

type service struct {
	// client is nil when OpenSearch is not configured.
	client *rest.Client
	logger *zap.Logger

	mutex sync.Mutex
	// ready means that the index exists.
	ready bool
}

// New creates the service. An empty address switches it off.
func New(baseURL string, logger *zap.Logger) Service {
	if baseURL == "" {
		return &service{logger: logger}
	}

	return &service{client: rest.New("opensearch", baseURL, timeout), logger: logger}
}

func (s *service) FindPosts(ctx context.Context, query Query) ([]string, error) {
	if s.client == nil {
		return nil, ErrDisabled
	}

	answer, err := rest.DoJSON[searchAnswer](ctx, s.client, rest.Request{
		Method: http.MethodPost,
		Path:   indexPath + "/_search",
		JSON:   newSearch(query),
	})
	if err != nil {
		return nil, err
	}

	ids := make([]string, 0, len(answer.Hits.Hits))
	for _, hit := range answer.Hits.Hits {
		ids = append(ids, hit.ID)
	}

	return ids, nil
}

func (s *service) IndexPost(ctx context.Context, post entities.Post) {
	if s.client == nil {
		return
	}

	// The post is already saved, so finish the work even if the author has closed the page.
	ctx = context.WithoutCancel(ctx)

	err := s.ensureIndex(ctx)
	if err == nil {
		err = s.save(ctx, post, url.Values{"refresh": {"wait_for"}})
	}

	if err != nil {
		s.logger.Warn("Cannot add a post to the search index", zap.String("post", post.ID), zap.Error(err))
	}
}

func (s *service) RemovePost(ctx context.Context, id string) {
	if s.client == nil {
		return
	}

	_, err := s.client.Do(context.WithoutCancel(ctx), rest.Request{
		Method: http.MethodDelete,
		Path:   documentPath + url.PathEscape(id),
		Query:  url.Values{"refresh": {"wait_for"}},
	})
	if err != nil && !isNotFound(err) {
		s.logger.Warn("Cannot remove a post from the search index", zap.String("post", id), zap.Error(err))
	}
}

func (s *service) Reindex(ctx context.Context, posts []entities.Post) error {
	if s.client == nil {
		return ErrDisabled
	}

	// Only a new index gets new settings of the fields.
	_, err := s.client.Do(ctx, rest.Request{Method: http.MethodDelete, Path: indexPath})
	if err != nil && !isNotFound(err) {
		return err
	}

	if err = s.createIndex(ctx); err != nil {
		return err
	}

	for _, post := range posts {
		if err = s.save(ctx, post, nil); err != nil {
			return fmt.Errorf("index post %s: %w", post.ID, err)
		}
	}

	_, err = s.client.Do(ctx, rest.Request{Method: http.MethodPost, Path: indexPath + "/_refresh"})

	return err
}

func (s *service) save(ctx context.Context, post entities.Post, query url.Values) error {
	_, err := s.client.Do(ctx, rest.Request{
		Method: http.MethodPut,
		Path:   documentPath + url.PathEscape(post.ID),
		Query:  query,
		JSON:   newDocument(post),
	})

	return err
}

// ensureIndex asks OpenSearch once. Without an index the first document would create one with wrong field types.
func (s *service) ensureIndex(ctx context.Context) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.ready {
		return nil
	}

	_, err := s.client.Do(ctx, rest.Request{Method: http.MethodHead, Path: indexPath})
	if isNotFound(err) {
		err = s.createIndex(ctx)
	}

	s.ready = err == nil

	return err
}

func (s *service) createIndex(ctx context.Context) error {
	_, err := s.client.Do(ctx, rest.Request{Method: http.MethodPut, Path: indexPath, JSON: newIndex()})

	return err
}

func isNotFound(err error) bool {
	status, ok := errors.AsType[*rest.StatusError](err)

	return ok && status.Status == http.StatusNotFound
}
