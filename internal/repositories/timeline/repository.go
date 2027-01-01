// Package timeline stores entries of the timeline of language models.
package timeline

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

var (
	//go:embed queries/get_models.sql
	getModelsQuery string
	//go:embed queries/save_model.sql
	saveModelQuery string
	//go:embed queries/delete_model.sql
	deleteModelQuery string
)

//go:generate go tool mockgen -source=repository.go -destination=mocks/repository.go -package=mocks

// Repository stores timeline entries.
type Repository interface {
	// GetModels returns all entries, the oldest release first.
	GetModels(ctx context.Context) ([]entities.TimelineModel, error)
	// SaveModel creates the entry or replaces the one with the same id.
	// It returns repositories.ErrDuplicate when another entry has the slug.
	SaveModel(ctx context.Context, model entities.TimelineModel) (saved entities.TimelineModel, created bool, err error)
	// DeleteModel returns repositories.ErrNotFound when there is no such entry.
	DeleteModel(ctx context.Context, id string) error
}

type repository struct {
	db *postgres.DB
}

// New creates the repository.
func New(db *postgres.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetModels(ctx context.Context) ([]entities.TimelineModel, error) {
	models, err := postgres.Select[entities.TimelineModel](ctx, r.db, getModelsQuery, nil)
	if err != nil {
		return nil, fmt.Errorf("timeline repository: get models: %w", err)
	}

	return models, nil
}

func (r *repository) SaveModel(
	ctx context.Context,
	model entities.TimelineModel,
) (saved entities.TimelineModel, created bool, err error) {
	type row struct {
		entities.TimelineModel

		Created bool `db:"created"`
	}

	result, err := postgres.Get[row](ctx, r.db, saveModelQuery, pgx.NamedArgs{
		"id":             model.ID,
		"slug":           model.Slug,
		"vendor":         model.Vendor,
		"name":           model.Name,
		"release_date":   model.ReleaseDate,
		"context_tokens": model.ContextTokens,
		"params":         model.Params,
		"highlight":      model.Highlight,
		"description":    model.Description,
		"capabilities":   model.Capabilities,
		"source_url":     model.SourceURL,
		"wiki_url":       model.WikiURL,
		"fun_fact":       model.FunFact,
	})
	if err != nil {
		return saved, false, fmt.Errorf("timeline repository: save model: %w", err)
	}

	return result.TimelineModel, result.Created, nil
}

func (r *repository) DeleteModel(ctx context.Context, id string) error {
	deleted, err := postgres.Exec(ctx, r.db, deleteModelQuery, pgx.NamedArgs{"id": id})
	if err == nil && deleted == 0 {
		err = repositories.ErrNotFound
	}

	if err != nil {
		return fmt.Errorf("timeline repository: delete model: %w", err)
	}

	return nil
}
