package benchmarks_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/benchmarks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres/postgrestest"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

func TestSnapshots(t *testing.T) {
	db := postgrestest.New(t, postgrestest.Blog)
	repository := benchmarks.New(db)

	_, err := repository.GetSnapshot(t.Context())
	require.ErrorIs(t, err, repositories.ErrNotFound)

	now := time.Date(2026, time.December, 15, 10, 0, 0, 0, time.UTC)
	snapshot := entities.BenchmarkSnapshot{
		FetchedAt: timestamp.New(now),
		Samples: []entities.BenchmarkSample{{
			Slug: "gpt-7", Full: entities.Readings{"max": {Score: 64.03571428571429, Tokens: 1, TotalTokens: 2}}, Code: entities.Readings{},
		}},
		FeaturedKeys: []string{},
	}

	for i := range 92 {
		// The last import wins even when its data is older.
		snapshot.SourceHash = fmt.Sprintf("%064d", i)
		require.NoError(t, repository.CreateSnapshot(t.Context(), snapshot, now.Add(-time.Duration(i)*time.Hour)))
	}

	saved, err := repository.GetSnapshot(t.Context())
	require.NoError(t, err)
	require.Equal(t, snapshot, saved)

	oldest, err := postgres.Values[string](t.Context(), db, "SELECT source_hash FROM benchmark_snapshots ORDER BY id", nil)
	require.NoError(t, err)
	require.Len(t, oldest, 90)
	require.Equal(t, "2", strings.TrimLeft(oldest[0], "0"))
}

func TestAttempts(t *testing.T) {
	repository := benchmarks.New(postgrestest.New(t, postgrestest.Blog))
	start := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)

	for hour := range 170 {
		require.NoError(t, repository.CreateAttempt(t.Context(), entities.BenchmarkAttempt{
			CheckedAt: start.Add(time.Duration(hour) * time.Hour),
			Status:    entities.AttemptFailed,
			Added:     []string{},
			Sources:   []entities.SourceStatus{{Name: "a", URL: "b", Status: entities.SourceError}},
			Error:     new("offline"),
		}))
	}

	last := start.Add(169 * time.Hour)
	require.NoError(t, repository.SaveAlert(t.Context(), last, last.Add(time.Second)))

	attempts, err := repository.GetAttempts(t.Context())
	require.NoError(t, err)
	require.Len(t, attempts, 168)
	require.True(t, attempts[0].CheckedAt.Equal(last))
	require.True(t, attempts[0].AlertedAt.Equal(last.Add(time.Second)))
	require.True(t, attempts[167].CheckedAt.Equal(start.Add(2*time.Hour)))
}

func TestGetCatalog(t *testing.T) {
	db := postgrestest.New(t, postgrestest.Blog)

	_, err := postgres.Exec(t.Context(), db, `
		INSERT INTO model_releases (id, vendor, model, version, slug, released_at, source_url) VALUES
			('1', 'OpenAI', 'GPT-6.2', 'Astra', 'gpt-6-2', '2026-10-01T23:30:00Z', 'https://example.com'),
			('2', 'OpenAI', 'GPT-6.3', 'Astra', 'gpt-6-3', '2026-12-11T00:00:00Z', 'https://example.com'),
			('3', 'OpenAI', 'Text-Embedding', '5', 'embedding', '2026-12-11T00:00:00Z', 'https://example.com')`, nil)
	require.NoError(t, err)

	_, err = postgres.Exec(t.Context(), db, `
		INSERT INTO llm_timeline_models (id, slug, vendor, name, release_date, highlight, description, capabilities, source_url) VALUES
			('llama-5', 'llama-5', 'Meta', 'Llama 5', '2026-12-31', '', '', '["open-weights"]', 'https://example.com')`, nil)
	require.NoError(t, err)

	catalog, err := benchmarks.New(db).GetCatalog(t.Context())
	require.NoError(t, err)
	require.Equal(t, []entities.CatalogModel{
		{ID: "release-gpt-6-3", Vendor: "OpenAI", Name: "GPT-6.3", Version: "Astra", Released: "2026-12-11"},
		{ID: "release-gpt-6-2", Vendor: "OpenAI", Name: "GPT-6.2", Version: "Astra", Released: "2026-10-01"},
		{ID: "llama-5", Vendor: "Meta", Name: "Llama 5", Released: "2026-12-31", Open: true},
	}, catalog)
}
