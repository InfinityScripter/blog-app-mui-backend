// Package benchmarks keeps measurements of language models fresh: it checks the sources, refuses incomplete data
// and keeps what changed.
package benchmarks

import (
	"context"
	"errors"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/alerts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/measurements"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/modelfacts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	benchmarksrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/benchmarks"
)

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service checks and publishes measurements.
type Service interface {
	// GetSnapshot returns the last published snapshot, or nil when there is none.
	GetSnapshot(ctx context.Context) (*entities.BenchmarkSnapshot, error)
	// GetAttempts returns the journal of checks, the newest first.
	GetAttempts(ctx context.Context) ([]entities.BenchmarkAttempt, error)
	// Refresh checks the sources now.
	Refresh(ctx context.Context) (Result, error)
	// RefreshHourly does nothing when this hour already has a check.
	RefreshHourly(ctx context.Context) error
}

// Result is a successful check.
type Result struct {
	Changed bool
	// SkippedEfforts are modes that the service does not know.
	SkippedEfforts []string
	FetchedAt      time.Time
	Families       int
	Sources        []entities.SourceStatus
}

type service struct {
	repository   benchmarksrepo.Repository
	measurements measurements.Client
	sources      []modelfacts.Source
	alerts       alerts.Client
	logger       *zap.Logger
}

// New creates the service. When two sources know the same field, the later one wins.
func New(
	repository benchmarksrepo.Repository,
	measurementsClient measurements.Client,
	sources []modelfacts.Source,
	alertsClient alerts.Client,
	logger *zap.Logger,
) Service {
	return &service{
		repository:   repository,
		measurements: measurementsClient,
		sources:      sources,
		alerts:       alertsClient,
		logger:       logger,
	}
}

func (s *service) GetSnapshot(ctx context.Context) (*entities.BenchmarkSnapshot, error) {
	snapshot, err := s.repository.GetSnapshot(ctx)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &snapshot, nil
}

func (s *service) GetAttempts(ctx context.Context) ([]entities.BenchmarkAttempt, error) {
	return s.repository.GetAttempts(ctx)
}

func (s *service) Refresh(ctx context.Context) (Result, error) {
	var result Result

	done, err := s.repository.DoExclusively(ctx, func(ctx context.Context) error {
		var err error

		result, err = s.check(ctx)

		return err
	})
	if err == nil && !done {
		err = failure(http.StatusConflict, "Refresh in progress")
	}

	return result, err
}

func (s *service) RefreshHourly(ctx context.Context) error {
	_, err := s.repository.DoExclusively(ctx, func(ctx context.Context) error {
		attempts, err := s.repository.GetAttempts(ctx)
		if err != nil {
			return err
		}

		// A restart of the service must not add checks, but it repeats the check that it interrupted.
		if len(attempts) > 0 && !attempts[0].CheckedAt.Before(time.Now().Truncate(time.Hour)) && !isInterrupted(attempts[0]) {
			return nil
		}

		_, err = s.check(ctx)

		return err
	})

	return err
}

func isInterrupted(attempt entities.BenchmarkAttempt) bool {
	return attempt.Error != nil && *attempt.Error == errStopped
}

// failure repeats the text in the field "error": the clients of this domain read it there.
func failure(status int, text string) *apperr.Error {
	return apperr.New(status, text).With("error", text)
}
