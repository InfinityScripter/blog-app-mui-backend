// Package changelog stores releases of language models.
package changelog

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

var (
	//go:embed queries/count_releases.sql
	countReleasesQuery string
	//go:embed queries/get_releases.sql
	getReleasesQuery string
	//go:embed queries/get_release_by_slug.sql
	getReleaseBySlugQuery string
	//go:embed queries/get_slugs.sql
	getSlugsQuery string
	//go:embed queries/create_release.sql
	createReleaseQuery string
)

//go:generate go tool mockgen -source=repository.go -destination=mocks/repository.go -package=mocks

// Repository stores releases. The slug is unique.
type Repository interface {
	// GetReleases returns one page, the newest releases first, and the number of all releases for the filter.
	GetReleases(ctx context.Context, filter entities.ModelReleaseFilter) ([]entities.ModelRelease, int, error)
	GetReleaseBySlug(ctx context.Context, slug string) (entities.ModelRelease, error)
	GetSlugs(ctx context.Context) ([]string, error)
	// CreateRelease returns repositories.ErrDuplicate when the slug is taken.
	CreateRelease(ctx context.Context, release entities.ModelRelease) (entities.ModelRelease, error)
}

type repository struct {
	db *postgres.DB
}

// New creates the repository.
func New(db *postgres.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetReleases(ctx context.Context, filter entities.ModelReleaseFilter) ([]entities.ModelRelease, int, error) {
	args := pgx.NamedArgs{"vendor": filter.Vendor, "limit": filter.Limit, "offset": filter.Offset}

	total, err := postgres.Value[int](ctx, r.db, countReleasesQuery, args)
	if err != nil {
		return nil, 0, fmt.Errorf("changelog repository: count releases: %w", err)
	}

	releases, err := postgres.Select[entities.ModelRelease](ctx, r.db, getReleasesQuery, args)
	if err != nil {
		return nil, 0, fmt.Errorf("changelog repository: get releases: %w", err)
	}

	return releases, total, nil
}

func (r *repository) GetReleaseBySlug(ctx context.Context, slug string) (entities.ModelRelease, error) {
	release, err := postgres.Get[entities.ModelRelease](ctx, r.db, getReleaseBySlugQuery, pgx.NamedArgs{"slug": slug})
	if err != nil {
		return release, fmt.Errorf("changelog repository: get release by slug: %w", err)
	}

	return release, nil
}

func (r *repository) GetSlugs(ctx context.Context) ([]string, error) {
	slugs, err := postgres.Values[string](ctx, r.db, getSlugsQuery, nil)
	if err != nil {
		return nil, fmt.Errorf("changelog repository: get slugs: %w", err)
	}

	return slugs, nil
}

func (r *repository) CreateRelease(ctx context.Context, release entities.ModelRelease) (entities.ModelRelease, error) {
	created, err := postgres.Get[entities.ModelRelease](ctx, r.db, createReleaseQuery, pgx.NamedArgs{
		"id":             release.ID,
		"slug":           release.Slug,
		"vendor":         release.Vendor,
		"model":          release.Model,
		"version":        release.Version,
		"released_at":    release.ReleasedAt,
		"context_tokens": release.ContextTokens,
		"price_in":       release.PriceIn,
		"price_out":      release.PriceOut,
		"changes":        release.Changes,
		"verdict":        release.Verdict,
		"source_url":     release.SourceURL,
		"source_name":    release.SourceName,
	})
	if err != nil {
		return created, fmt.Errorf("changelog repository: create release: %w", err)
	}

	return created, nil
}
