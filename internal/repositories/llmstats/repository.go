// Package llmstats stores the last bundle with statistics of language models.
package llmstats

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

// latestID is the only row of the table: a new bundle replaces the old one.
const latestID = "latest"

var (
	//go:embed queries/get_snapshot.sql
	getSnapshotQuery string
	//go:embed queries/save_snapshot.sql
	saveSnapshotQuery string
)

//go:generate go tool mockgen -source=repository.go -destination=mocks/repository.go -package=mocks

// Repository stores one bundle.
type Repository interface {
	// GetSnapshot returns repositories.ErrNotFound before the first bundle.
	GetSnapshot(ctx context.Context) (entities.StatsSnapshot, error)
	// SaveSnapshot returns the time of the save.
	SaveSnapshot(ctx context.Context, bundle json.RawMessage, generatedAt time.Time) (time.Time, error)
}

type repository struct {
	db *postgres.DB
}

// New creates the repository.
func New(db *postgres.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetSnapshot(ctx context.Context) (entities.StatsSnapshot, error) {
	snapshot, err := postgres.Get[entities.StatsSnapshot](ctx, r.db, getSnapshotQuery, pgx.NamedArgs{"id": latestID})
	if err != nil {
		return snapshot, fmt.Errorf("llm stats repository: get snapshot: %w", err)
	}

	return snapshot, nil
}

func (r *repository) SaveSnapshot(ctx context.Context, bundle json.RawMessage, generatedAt time.Time) (time.Time, error) {
	pushedAt, err := postgres.Value[time.Time](ctx, r.db, saveSnapshotQuery, pgx.NamedArgs{
		"id":           latestID,
		"bundle":       bundle,
		"generated_at": generatedAt,
	})
	if err != nil {
		return pushedAt, fmt.Errorf("llm stats repository: save snapshot: %w", err)
	}

	return pushedAt, nil
}
