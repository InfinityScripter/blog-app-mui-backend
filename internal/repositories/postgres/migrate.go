package postgres

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

const (
	createJournal = `
  CREATE TABLE IF NOT EXISTS schema_migrations (
    id TEXT PRIMARY KEY,
    checksum TEXT NOT NULL,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
  )
`
	selectJournal = `SELECT id, checksum FROM schema_migrations`
	insertJournal = `INSERT INTO schema_migrations (id, checksum) VALUES (@id, @checksum)`
)

type migration struct {
	// id is the key in the journal, for example 0001_baseline.
	id       string
	sql      string
	checksum string
	// bestEffort means that old data may block the migration. The next start tries again.
	bestEffort bool
}

type manifest struct {
	BestEffort []string `yaml:"best_effort"`
}

// Migrate applies the migrations that the journal does not have yet, in order, each one in a transaction.
// An advisory lock keeps two starting copies of the service apart.
func (db *DB) Migrate(ctx context.Context, files fs.FS, database string, logger *zap.Logger) error {
	migrations, err := readMigrations(files, database)
	if err != nil {
		return err
	}

	connection, err := db.pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("migrate %s: connect: %w", database, err)
	}
	defer connection.Release()

	conn := connection.Conn()
	lock := lockKey(lockName(database))

	if _, err = conn.Exec(ctx, "SELECT pg_advisory_lock($1)", lock); err != nil {
		return fmt.Errorf("migrate %s: lock: %w", database, err)
	}

	defer func() {
		_, _ = conn.Exec(context.WithoutCancel(ctx), "SELECT pg_advisory_unlock($1)", lock)
	}()

	applied, err := readJournal(ctx, conn)
	if err != nil {
		return fmt.Errorf("migrate %s: %w", database, err)
	}

	for _, item := range migrations {
		checksum, done := applied[item.id]

		switch {
		case !done:
			err = apply(ctx, conn, item)
		case checksum != item.checksum:
			logger.Warn("An applied migration was edited, add a new file instead", zap.String("migration", item.id))
		}

		if err != nil && item.bestEffort {
			logger.Warn("A best-effort migration failed, the next start tries again",
				zap.String("migration", item.id), zap.Error(err))

			err = nil
		}

		if err != nil {
			return fmt.Errorf("migrate %s: %s: %w", database, item.id, err)
		}
	}

	return nil
}

func apply(ctx context.Context, conn *pgx.Conn, item migration) error {
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		// The simple protocol allows several statements in one file.
		if _, err := tx.Exec(ctx, item.sql, pgx.QueryExecModeSimpleProtocol); err != nil {
			return err
		}

		_, err := tx.Exec(ctx, insertJournal, pgx.NamedArgs{"id": item.id, "checksum": item.checksum})

		return err
	})
}

func readJournal(ctx context.Context, conn *pgx.Conn) (map[string]string, error) {
	if _, err := conn.Exec(ctx, createJournal); err != nil {
		return nil, fmt.Errorf("create journal: %w", err)
	}

	rows, err := conn.Query(ctx, selectJournal)
	if err != nil {
		return nil, fmt.Errorf("read journal: %w", err)
	}

	applied := make(map[string]string)

	var id, checksum string

	_, err = pgx.ForEachRow(rows, []any{&id, &checksum}, func() error {
		applied[id] = checksum

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read journal: %w", err)
	}

	return applied, nil
}

// readMigrations reads V0001__name.sql files. The order of names is the order of changes.
func readMigrations(files fs.FS, database string) ([]migration, error) {
	root := path.Join("postgresql", database)

	rawManifest, err := fs.ReadFile(files, path.Join(root, "migrations.yml"))
	if err != nil {
		return nil, fmt.Errorf("migrate %s: %w", database, err)
	}

	var options manifest
	if err = yaml.Unmarshal(rawManifest, &options); err != nil {
		return nil, fmt.Errorf("migrate %s: parse migrations.yml: %w", database, err)
	}

	names, err := fs.Glob(files, path.Join(root, "migrations", "V*.sql"))
	if err != nil {
		return nil, fmt.Errorf("migrate %s: %w", database, err)
	}

	slices.Sort(names)

	migrations := make([]migration, 0, len(names))

	for _, name := range names {
		version, title, ok := strings.Cut(strings.TrimSuffix(path.Base(name), ".sql"), "__")
		if !ok {
			return nil, fmt.Errorf("migrate %s: %s must look like V0001__name.sql", database, name)
		}

		content, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, fmt.Errorf("migrate %s: %w", database, err)
		}

		sum := sha256.Sum256(content)

		migrations = append(migrations, migration{
			id:         strings.TrimPrefix(version, "V") + "_" + title,
			sql:        string(content),
			checksum:   hex.EncodeToString(sum[:]),
			bestEffort: slices.Contains(options.BestEffort, version),
		})
	}

	return migrations, nil
}

// lockName returns the name that the previous backend used. During a switch or a rollback both versions may start
// at once, and one lock keeps them from applying the same migration.
func lockName(database string) string {
	switch database {
	case "blog_app":
		return "db"
	case "dogs_teacher":
		return "dogs-db"
	default:
		return database
	}
}

// lockKey is a stable number for a named advisory lock.
func lockKey(name string) int64 {
	var key int64

	for _, letter := range name {
		key = (key*31 + int64(letter)) % 2_147_483_647
	}

	return key
}
