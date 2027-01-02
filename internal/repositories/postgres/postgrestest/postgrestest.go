// Package postgrestest gives every repository test its own empty database with the current schema.
package postgrestest

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
	"github.com/InfinityScripter/blog-app-mui-backend/migrations"
)

// Names of the databases from the migrations folder.
const (
	Blog = "blog_app"
	Dogs = "dogs_teacher"
)

const (
	variable       = "TEST_DATABASE_URL"
	maxConnections = 4
)

// New creates a database, applies migrations and drops the database after the test.
// TEST_DATABASE_URL is a server where the tests may create databases. `go test -short` skips these tests.
func New(t *testing.T, schema string) *postgres.DB {
	t.Helper()

	if testing.Short() {
		t.Skip("needs PostgreSQL")
	}

	server := os.Getenv(variable)
	require.NotEmpty(t, server, "set %s or run go test -short", variable)

	name := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	execute(t, server, "CREATE DATABASE "+name)
	t.Cleanup(func() { execute(t, server, "DROP DATABASE "+name+" WITH (FORCE)") })

	address, err := url.Parse(server)
	require.NoError(t, err)

	address.Path = "/" + name

	db, err := postgres.New(t.Context(), address.String(), maxConnections)
	require.NoError(t, err)
	t.Cleanup(db.Close)

	require.NoError(t, db.Migrate(t.Context(), migrations.Files, schema, zap.NewNop()))

	return db
}

func execute(t *testing.T, server, query string) {
	t.Helper()

	// Cleanup runs after the context of the test ends.
	ctx := context.WithoutCancel(t.Context())

	conn, err := pgx.Connect(ctx, server)
	require.NoError(t, err)

	defer func() { _ = conn.Close(ctx) }()

	_, err = conn.Exec(ctx, query)
	require.NoError(t, err)
}
