// Package translations stores translated texts of posts.
package translations

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

var (
	//go:embed queries/get_translation.sql
	getTranslationQuery string
	//go:embed queries/get_summaries.sql
	getSummariesQuery string
	//go:embed queries/save_translation.sql
	saveTranslationQuery string
	//go:embed queries/get_published_posts.sql
	getPublishedPostsQuery string
)

//go:generate go tool mockgen -source=repository.go -destination=mocks/repository.go -package=mocks

// Repository stores one translation per post and language.
type Repository interface {
	// GetTranslation returns repositories.ErrNotFound when nobody has translated the post yet.
	GetTranslation(ctx context.Context, postID string, lang entities.Lang) (entities.Translation, error)
	// GetSummaries returns the stored translations of the posts by post id. Their content is empty.
	GetSummaries(ctx context.Context, postIDs []string, lang entities.Lang) (map[string]entities.Translation, error)
	// SaveTranslation replaces the stored translation, unless that one is better: a failure does not replace
	// a good translation of the same text, and a summary does not replace a full one.
	SaveTranslation(ctx context.Context, translation entities.Translation) error
	// GetPublishedPosts returns the original texts of all posts that visitors see.
	GetPublishedPosts(ctx context.Context) ([]entities.PostTexts, error)
}

type repository struct {
	db *postgres.DB
}

// New creates the repository.
func New(db *postgres.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetTranslation(ctx context.Context, postID string, lang entities.Lang) (entities.Translation, error) {
	args := pgx.NamedArgs{"post_id": postID, "lang": lang}

	translation, err := postgres.Get[entities.Translation](ctx, r.db, getTranslationQuery, args)
	if err != nil {
		return entities.Translation{}, fmt.Errorf("translations repository: get translation: %w", err)
	}

	return translation, nil
}

func (r *repository) GetSummaries(
	ctx context.Context,
	postIDs []string,
	lang entities.Lang,
) (map[string]entities.Translation, error) {
	args := pgx.NamedArgs{"post_ids": postIDs, "lang": lang}

	rows, err := postgres.Select[entities.Translation](ctx, r.db, getSummariesQuery, args)
	if err != nil {
		return nil, fmt.Errorf("translations repository: get summaries: %w", err)
	}

	summaries := make(map[string]entities.Translation, len(rows))
	for _, row := range rows {
		summaries[row.PostID] = row
	}

	return summaries, nil
}

func (r *repository) SaveTranslation(ctx context.Context, translation entities.Translation) error {
	_, err := postgres.Exec(ctx, r.db, saveTranslationQuery, pgx.NamedArgs{
		"post_id":     translation.PostID,
		"lang":        translation.Lang,
		"title":       translation.Title,
		"description": translation.Description,
		"content":     translation.Content,
		"source_hash": translation.SourceHash,
		"status":      translation.Status,
		"scope":       translation.Scope,
	})
	if err != nil {
		return fmt.Errorf("translations repository: save translation: %w", err)
	}

	return nil
}

func (r *repository) GetPublishedPosts(ctx context.Context) ([]entities.PostTexts, error) {
	posts, err := postgres.Select[entities.PostTexts](ctx, r.db, getPublishedPostsQuery, nil)
	if err != nil {
		return nil, fmt.Errorf("translations repository: get published posts: %w", err)
	}

	return posts, nil
}
