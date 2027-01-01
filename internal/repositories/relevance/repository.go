// Package relevance reads what the relevance filter of the news bot decided. The bot writes its decisions to the audit trail.
package relevance

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

var (
	//go:embed queries/count_decisions.sql
	countDecisionsQuery string
	//go:embed queries/count_stages.sql
	countStagesQuery string
	//go:embed queries/get_dropped.sql
	getDroppedQuery string
)

// Counts are decisions by their result. ShadowDropped is news that the filter would drop, but it only watches.
type Counts struct {
	Kept          int `db:"kept"`
	ShadowDropped int `db:"shadow_dropped"`
	Dropped       int `db:"dropped"`
}

// Stage is a step of the filter that drops news: a list of words or a language model.
type Stage struct {
	Name      string `db:"stage"`
	Decisions int    `db:"decisions"`
}

// Dropped is one piece of news that did not pass.
type Dropped struct {
	Title  string `db:"title"`
	Stage  string `db:"stage"`
	Score  string `db:"score"`
	Reason string `db:"reason"`
}

// Repository reads decisions of the last days.
type Repository interface {
	CountDecisions(ctx context.Context, days int) (Counts, error)
	CountStages(ctx context.Context, days int) ([]Stage, error)
	// GetDropped returns decisions of the language model first: only they can be wrong in a way that is hard to see.
	GetDropped(ctx context.Context, days, limit int) ([]Dropped, error)
}

type repository struct {
	db *postgres.DB
}

// New creates the repository.
func New(db *postgres.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CountDecisions(ctx context.Context, days int) (Counts, error) {
	counts, err := postgres.Get[Counts](ctx, r.db, countDecisionsQuery, pgx.NamedArgs{"days": days})
	if err != nil {
		return counts, fmt.Errorf("relevance repository: count decisions: %w", err)
	}

	return counts, nil
}

func (r *repository) CountStages(ctx context.Context, days int) ([]Stage, error) {
	stages, err := postgres.Select[Stage](ctx, r.db, countStagesQuery, pgx.NamedArgs{"days": days})
	if err != nil {
		return nil, fmt.Errorf("relevance repository: count stages: %w", err)
	}

	return stages, nil
}

func (r *repository) GetDropped(ctx context.Context, days, limit int) ([]Dropped, error) {
	dropped, err := postgres.Select[Dropped](ctx, r.db, getDroppedQuery, pgx.NamedArgs{"days": days, "limit": limit})
	if err != nil {
		return nil, fmt.Errorf("relevance repository: get dropped: %w", err)
	}

	return dropped, nil
}
