// Package benchmarks stores measurements of language models and the journal of their checks.
package benchmarks

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

const (
	// keepSnapshots leaves enough versions to look into a wrong publication.
	keepSnapshots = 90
	// keepAttempts is a week of hourly checks.
	keepAttempts = 168
	refreshLock  = "benchmarks"
)

var (
	//go:embed queries/get_snapshot.sql
	getSnapshotQuery string
	//go:embed queries/create_snapshot.sql
	createSnapshotQuery string
	//go:embed queries/delete_old_snapshots.sql
	deleteOldSnapshotsQuery string
	//go:embed queries/get_attempts.sql
	getAttemptsQuery string
	//go:embed queries/create_attempt.sql
	createAttemptQuery string
	//go:embed queries/delete_old_attempts.sql
	deleteOldAttemptsQuery string
	//go:embed queries/save_alert.sql
	saveAlertQuery string
	//go:embed queries/get_catalog.sql
	getCatalogQuery string
)

//go:generate go tool mockgen -source=repository.go -destination=mocks/repository.go -package=mocks

// Repository stores snapshots and the journal.
type Repository interface {
	// GetSnapshot returns the last published snapshot or repositories.ErrNotFound.
	GetSnapshot(ctx context.Context) (entities.BenchmarkSnapshot, error)
	// CreateSnapshot publishes the snapshot and removes very old ones.
	CreateSnapshot(ctx context.Context, snapshot entities.BenchmarkSnapshot, publishedAt time.Time) error
	// GetAttempts returns the journal, the newest check first.
	GetAttempts(ctx context.Context) ([]entities.BenchmarkAttempt, error)
	// CreateAttempt adds a check to the journal and removes very old ones.
	CreateAttempt(ctx context.Context, attempt entities.BenchmarkAttempt) error
	// SaveAlert remembers when the owner was warned.
	SaveAlert(ctx context.Context, checkedAt, alertedAt time.Time) error
	// GetCatalog returns released models: first the release feed, then the timeline, the newest first in each.
	GetCatalog(ctx context.Context) ([]entities.CatalogModel, error)
	// DoExclusively runs fn unless another instance or request is running it. It returns false when fn did not run.
	DoExclusively(ctx context.Context, fn func(ctx context.Context) error) (bool, error)
}

type repository struct {
	db *postgres.DB
}

// New creates the repository.
func New(db *postgres.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetSnapshot(ctx context.Context) (entities.BenchmarkSnapshot, error) {
	snapshot, err := postgres.Value[entities.BenchmarkSnapshot](ctx, r.db, getSnapshotQuery, nil)
	if err != nil {
		return snapshot, fmt.Errorf("benchmarks repository: get snapshot: %w", err)
	}

	return snapshot, nil
}

func (r *repository) CreateSnapshot(ctx context.Context, snapshot entities.BenchmarkSnapshot, publishedAt time.Time) error {
	err := r.db.DoInTransaction(ctx, func(ctx context.Context) error {
		_, err := postgres.Exec(ctx, r.db, createSnapshotQuery, pgx.NamedArgs{
			"snapshot":     snapshot,
			"fetched_at":   snapshot.FetchedAt.Time,
			"source_hash":  snapshot.SourceHash,
			"published_at": publishedAt,
		})
		if err != nil {
			return err
		}

		_, err = postgres.Exec(ctx, r.db, deleteOldSnapshotsQuery, pgx.NamedArgs{"keep": keepSnapshots})

		return err
	})
	if err != nil {
		return fmt.Errorf("benchmarks repository: create snapshot: %w", err)
	}

	return nil
}

func (r *repository) GetAttempts(ctx context.Context) ([]entities.BenchmarkAttempt, error) {
	attempts, err := postgres.Select[entities.BenchmarkAttempt](ctx, r.db, getAttemptsQuery, pgx.NamedArgs{"limit": keepAttempts})
	if err != nil {
		return nil, fmt.Errorf("benchmarks repository: get attempts: %w", err)
	}

	return attempts, nil
}

func (r *repository) CreateAttempt(ctx context.Context, attempt entities.BenchmarkAttempt) error {
	err := r.db.DoInTransaction(ctx, func(ctx context.Context) error {
		_, err := postgres.Exec(ctx, r.db, createAttemptQuery, pgx.NamedArgs{
			"checked_at":        attempt.CheckedAt,
			"status":            attempt.Status,
			"published":         attempt.Published,
			"last_published_at": attempt.LastPublishedAt,
			"fetched_at":        attempt.FetchedAt,
			"families":          attempt.Families,
			"added":             attempt.Added,
			"sources":           attempt.Sources,
			"error":             attempt.Error,
		})
		if err != nil {
			return err
		}

		_, err = postgres.Exec(ctx, r.db, deleteOldAttemptsQuery, pgx.NamedArgs{"keep": keepAttempts})

		return err
	})
	if err != nil {
		return fmt.Errorf("benchmarks repository: create attempt: %w", err)
	}

	return nil
}

func (r *repository) SaveAlert(ctx context.Context, checkedAt, alertedAt time.Time) error {
	_, err := postgres.Exec(ctx, r.db, saveAlertQuery, pgx.NamedArgs{"checked_at": checkedAt, "alerted_at": alertedAt})
	if err != nil {
		return fmt.Errorf("benchmarks repository: save alert: %w", err)
	}

	return nil
}

func (r *repository) GetCatalog(ctx context.Context) ([]entities.CatalogModel, error) {
	models, err := postgres.Select[entities.CatalogModel](ctx, r.db, getCatalogQuery, nil)
	if err != nil {
		return nil, fmt.Errorf("benchmarks repository: get catalog: %w", err)
	}

	return models, nil
}

func (r *repository) DoExclusively(ctx context.Context, fn func(ctx context.Context) error) (bool, error) {
	return r.db.DoWithLock(ctx, refreshLock, fn)
}
