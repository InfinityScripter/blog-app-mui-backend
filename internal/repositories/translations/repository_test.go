package translations

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres/postgrestest"
)

func newTranslation(title, hash string, status entities.TranslationStatus, scope entities.TranslationScope) entities.Translation {
	return entities.Translation{
		PostID:      "post-1",
		Lang:        entities.LangEN,
		Title:       title,
		Description: "description",
		Content:     "content",
		SourceHash:  hash,
		Status:      status,
		Scope:       scope,
	}
}

func TestRepositoryGetTranslation(t *testing.T) {
	repository := New(postgrestest.New(t, postgrestest.Blog))

	_, err := repository.GetTranslation(t.Context(), "post-1", entities.LangEN)
	require.ErrorIs(t, err, repositories.ErrNotFound)

	saved := newTranslation("title", "hash", entities.TranslationOK, entities.TranslationFull)
	require.NoError(t, repository.SaveTranslation(t.Context(), saved))

	stored, err := repository.GetTranslation(t.Context(), "post-1", entities.LangEN)
	require.NoError(t, err)
	require.WithinDuration(t, time.Now(), stored.UpdatedAt, time.Minute)

	stored.UpdatedAt = time.Time{}
	require.Equal(t, saved, stored)
}

func TestRepositorySaveTranslationKeepsTheBetterOne(t *testing.T) {
	const (
		ok      = entities.TranslationOK
		failed  = entities.TranslationFailed
		summary = entities.TranslationSummary
		full    = entities.TranslationFull
	)

	cases := []struct {
		name   string
		stored entities.Translation
		saved  entities.Translation
		want   string
	}{
		{"a failure keeps a good summary", newTranslation("old", "a", ok, summary), newTranslation("new", "a", failed, full), "old"},
		{"a summary keeps a full one", newTranslation("old", "a", ok, full), newTranslation("new", "a", ok, summary), "old"},
		{"a full one replaces a summary", newTranslation("old", "a", ok, summary), newTranslation("new", "a", ok, full), "new"},
		{"success replaces a failure", newTranslation("old", "a", failed, full), newTranslation("new", "a", ok, summary), "new"},
		{"a failure renews a failure", newTranslation("old", "a", failed, full), newTranslation("new", "a", failed, summary), "new"},
		{"another text replaces anything", newTranslation("old", "a", ok, full), newTranslation("new", "b", failed, summary), "new"},
	}

	repository := New(postgrestest.New(t, postgrestest.Blog))

	for index, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.stored.PostID = string(rune('a' + index))
			tc.saved.PostID = tc.stored.PostID

			require.NoError(t, repository.SaveTranslation(t.Context(), tc.stored))
			require.NoError(t, repository.SaveTranslation(t.Context(), tc.saved))

			stored, err := repository.GetTranslation(t.Context(), tc.stored.PostID, entities.LangEN)
			require.NoError(t, err)
			require.Equal(t, tc.want, stored.Title)
		})
	}
}

func TestRepositoryGetSummaries(t *testing.T) {
	repository := New(postgrestest.New(t, postgrestest.Blog))
	require.NoError(t, repository.SaveTranslation(
		t.Context(), newTranslation("title", "hash", entities.TranslationOK, entities.TranslationFull),
	))

	summaries, err := repository.GetSummaries(t.Context(), []string{"post-1", "post-2"}, entities.LangEN)

	require.NoError(t, err)
	require.Len(t, summaries, 1)
	require.Equal(t, "title", summaries["post-1"].Title)
	require.Empty(t, summaries["post-1"].Content)
}

func TestRepositoryGetPublishedPosts(t *testing.T) {
	db := postgrestest.New(t, postgrestest.Blog)

	for _, query := range []string{
		"INSERT INTO users (id, name, email) VALUES ('user-1', 'User', 'user@example.com')",
		`INSERT INTO posts (id, user_id, publish, title, description, content, created_at) VALUES
			('new', 'user-1', 'published', 'New', 'About', 'Text', '2026-01-02'),
			('draft', 'user-1', 'draft', 'Draft', '', '', '2026-01-01'),
			('old', 'user-1', 'published', 'Old', '', '', '2026-01-01')`,
	} {
		_, err := postgres.Exec(t.Context(), db, query, nil)
		require.NoError(t, err)
	}

	posts, err := New(db).GetPublishedPosts(t.Context())

	require.NoError(t, err)
	require.Equal(t, []entities.PostTexts{
		{ID: "old", Title: "Old"},
		{ID: "new", Title: "New", Description: "About", Content: "Text"},
	}, posts)
}
