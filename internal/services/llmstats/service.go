// Package llmstats keeps the last bundle with statistics of language models.
package llmstats

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	llmstatsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/llmstats"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service keeps one bundle.
type Service interface {
	// GetSnapshot returns nil before the first bundle.
	GetSnapshot(ctx context.Context) (*entities.StatsSnapshot, error)
	// SaveSnapshot replaces the bundle and returns the time of the save.
	SaveSnapshot(ctx context.Context, bundle json.RawMessage) (time.Time, error)
}

type service struct {
	repository llmstatsrepo.Repository
}

// New creates the service.
func New(repository llmstatsrepo.Repository) Service {
	return &service{repository: repository}
}

func (s *service) GetSnapshot(ctx context.Context) (*entities.StatsSnapshot, error) {
	snapshot, err := s.repository.GetSnapshot(ctx)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, nil
	}

	return &snapshot, err
}

func (s *service) SaveSnapshot(ctx context.Context, bundle json.RawMessage) (time.Time, error) {
	// These two fields tell a bundle from any other JSON that somebody sends by mistake.
	var required struct {
		Kpis json.RawMessage `json:"kpis"`
		Meta struct {
			GeneratedAt timestamp.Timestamp `json:"generatedAt"`
		} `json:"meta"`
	}

	err := json.Unmarshal(bundle, &required)
	if err != nil || len(required.Kpis) == 0 || required.Meta.GeneratedAt.IsZero() {
		return time.Time{}, apperr.BadRequest("Invalid stats bundle")
	}

	return s.repository.SaveSnapshot(ctx, bundle, required.Meta.GeneratedAt.Time)
}
