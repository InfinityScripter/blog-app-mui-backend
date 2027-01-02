package postgres_test

import (
	"context"
	"errors"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres/postgrestest"
)

const (
	insertSetting = "INSERT INTO app_settings (key, value) VALUES (@key, @value)"
	countSettings = "SELECT COUNT(*) FROM app_settings"
)

func TestNewRefusesPasswordWithAtSign(t *testing.T) {
	_, err := postgres.New(t.Context(), "postgresql://user:pass@word@127.0.0.1/blog_app", 1)

	require.EqualError(t, err, "postgres: parse connection string: write @ in the password as %40")
}

func TestTransaction(t *testing.T) {
	db := postgrestest.New(t, postgrestest.Blog)
	stop := errors.New("stop")

	insert := func(ctx context.Context, key string) error {
		_, err := postgres.Exec(ctx, db, insertSetting, pgx.NamedArgs{"key": key, "value": "1"})

		return err
	}

	err := db.DoInTransaction(t.Context(), func(ctx context.Context) error {
		require.NoError(t, insert(ctx, "outer"))

		return db.DoInTransaction(ctx, func(ctx context.Context) error {
			require.NoError(t, insert(ctx, "inner"))

			return stop
		})
	})
	require.ErrorIs(t, err, stop)

	count, err := postgres.Value[int](t.Context(), db, countSettings, nil)
	require.NoError(t, err)
	require.Zero(t, count)
}

func TestDoWithLock(t *testing.T) {
	db := postgrestest.New(t, postgrestest.Blog)
	stop := errors.New("stop")

	locked, err := db.DoWithLock(t.Context(), "job", func(ctx context.Context) error {
		again, err := db.DoWithLock(ctx, "job", func(context.Context) error { return errors.New("must not run") })
		require.NoError(t, err)
		require.False(t, again)

		other, err := db.DoWithLock(ctx, "other job", func(context.Context) error { return nil })
		require.NoError(t, err)
		require.True(t, other)

		return stop
	})
	require.True(t, locked)
	require.ErrorIs(t, err, stop)

	locked, err = db.DoWithLock(t.Context(), "job", func(context.Context) error { return nil })
	require.NoError(t, err)
	require.True(t, locked)
}

func TestErrors(t *testing.T) {
	db := postgrestest.New(t, postgrestest.Blog)
	args := pgx.NamedArgs{"key": "a", "value": "1"}

	_, err := postgres.Value[string](t.Context(), db, "SELECT value FROM app_settings WHERE key = @key", args)
	require.ErrorIs(t, err, repositories.ErrNotFound)

	_, err = postgres.Exec(t.Context(), db, insertSetting, args)
	require.NoError(t, err)

	_, err = postgres.Exec(t.Context(), db, insertSetting, args)
	require.ErrorIs(t, err, repositories.ErrDuplicate)
}

func TestMigrate(t *testing.T) {
	db := postgrestest.New(t, postgrestest.Blog)
	files := fstest.MapFS{
		"postgresql/blog_app/migrations.yml":               {Data: []byte("best_effort: [V9002]")},
		"postgresql/blog_app/migrations/V9001__first.sql":  {Data: []byte("CREATE TABLE first (id INT); INSERT INTO first VALUES (1);")},
		"postgresql/blog_app/migrations/V9002__unique.sql": {Data: []byte("CREATE UNIQUE INDEX first_id ON missing (id)")},
	}
	core, logs := observer.New(zap.WarnLevel)
	logger := zap.New(core)

	applied := func() []string {
		ids, err := postgres.Values[string](t.Context(), db, "SELECT id FROM schema_migrations WHERE id LIKE '9%' ORDER BY id", nil)
		require.NoError(t, err)

		return ids
	}

	// A best-effort migration fails: the service starts and the journal stays without it.
	require.NoError(t, db.Migrate(t.Context(), files, "blog_app", logger))
	require.Equal(t, []string{"9001_first"}, applied())
	require.Equal(t, 1, logs.Len())

	// The next start repeats only the failed migration.
	files["postgresql/blog_app/migrations/V9002__unique.sql"].Data = []byte("CREATE UNIQUE INDEX first_id ON first (id)")
	require.NoError(t, db.Migrate(t.Context(), files, "blog_app", logger))
	require.Equal(t, []string{"9001_first", "9002_unique"}, applied())

	// A strict migration that fails stops the start and leaves no traces.
	files["postgresql/blog_app/migrations/V9003__broken.sql"] = &fstest.MapFile{
		Data: []byte("CREATE TABLE second (id INT); SELECT broken;"),
	}
	require.ErrorContains(t, db.Migrate(t.Context(), files, "blog_app", logger), "9003_broken")

	tables, err := postgres.Value[int](t.Context(), db, "SELECT COUNT(*) FROM pg_tables WHERE tablename = 'second'", nil)
	require.NoError(t, err)
	require.Zero(t, tables)
}
