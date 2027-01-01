// Package postgres connects to PostgreSQL and runs queries for the repositories.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
)

// See https://www.postgresql.org/docs/16/errcodes-appendix.html.
const uniqueViolation = "23505"

const unlockTimeout = 5 * time.Second

type txKey struct{}

type querier interface {
	Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, query string, args ...any) (pgx.Rows, error)
}

// DB is one database. The pool connects on the first query.
type DB struct {
	pool *pgxpool.Pool
}

// New creates the pool. It fails only when the connection string is wrong.
func New(ctx context.Context, url string, maxConnections int32) (*DB, error) {
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("postgres: parse connection string: %w", err)
	}

	// The end of such a password becomes a part of the host, and a failed connection would print it to the log.
	if strings.Contains(config.ConnConfig.Host, "@") {
		return nil, errors.New("postgres: parse connection string: write @ in the password as %40")
	}

	config.MaxConns = maxConnections

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("postgres: create pool: %w", err)
	}

	return &DB{pool: pool}, nil
}

// Close waits for running queries and closes the connections.
func (db *DB) Close() {
	db.pool.Close()
}

// Ping checks that the database answers.
func (db *DB) Ping(ctx context.Context) error {
	return db.pool.Ping(ctx)
}

// DoInTransaction runs fn in one transaction. Queries inside fn must use the context that fn receives.
// A nested call joins the outer transaction.
func (db *DB) DoInTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}

	return pgx.BeginFunc(ctx, db.pool, func(tx pgx.Tx) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

// DoWithLock runs fn while this copy of the service holds the named lock. It returns false when somebody else holds it.
// The lock takes one connection of the pool, not a transaction, so fn may be slow.
func (db *DB) DoWithLock(ctx context.Context, name string, fn func(ctx context.Context) error) (bool, error) {
	connection, err := db.pool.Acquire(ctx)
	if err != nil {
		return false, fmt.Errorf("postgres: connect for a lock: %w", err)
	}
	defer connection.Release()

	var locked bool
	if err = connection.QueryRow(ctx, "SELECT pg_try_advisory_lock($1)", lockKey(name)).Scan(&locked); err != nil {
		return false, fmt.Errorf("postgres: lock %s: %w", name, err)
	}

	if !locked {
		return false, nil
	}

	defer func() {
		background, cancel := context.WithTimeout(context.WithoutCancel(ctx), unlockTimeout)
		defer cancel()

		// A connection that cannot unlock must not return to the pool with the lock.
		if _, err := connection.Exec(background, "SELECT pg_advisory_unlock($1)", lockKey(name)); err != nil {
			_ = connection.Conn().Close(background)
		}
	}()

	return true, fn(ctx)
}

func (db *DB) querier(ctx context.Context) querier {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}

	return db.pool
}

// Get returns one row as a struct with db tags. It returns repositories.ErrNotFound when there is no row.
func Get[T any](ctx context.Context, db *DB, query string, args pgx.NamedArgs) (T, error) {
	rows, err := db.querier(ctx).Query(ctx, query, args)
	if err != nil {
		var empty T

		return empty, wrap(err)
	}

	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[T])

	return row, wrap(err)
}

// Select returns all rows as structs with db tags.
func Select[T any](ctx context.Context, db *DB, query string, args pgx.NamedArgs) ([]T, error) {
	rows, err := db.querier(ctx).Query(ctx, query, args)
	if err != nil {
		return nil, wrap(err)
	}

	list, err := pgx.CollectRows(rows, pgx.RowToStructByName[T])

	return list, wrap(err)
}

// Value returns the only column of the only row. It returns repositories.ErrNotFound when there is no row.
func Value[T any](ctx context.Context, db *DB, query string, args pgx.NamedArgs) (T, error) {
	rows, err := db.querier(ctx).Query(ctx, query, args)
	if err != nil {
		var empty T

		return empty, wrap(err)
	}

	value, err := pgx.CollectExactlyOneRow(rows, pgx.RowTo[T])

	return value, wrap(err)
}

// Values returns the only column of all rows.
func Values[T any](ctx context.Context, db *DB, query string, args pgx.NamedArgs) ([]T, error) {
	rows, err := db.querier(ctx).Query(ctx, query, args)
	if err != nil {
		return nil, wrap(err)
	}

	list, err := pgx.CollectRows(rows, pgx.RowTo[T])

	return list, wrap(err)
}

// Exec runs a query without a result and returns the number of changed rows.
func Exec(ctx context.Context, db *DB, query string, args pgx.NamedArgs) (int64, error) {
	tag, err := db.querier(ctx).Exec(ctx, query, args)

	return tag.RowsAffected(), wrap(err)
}

func wrap(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return repositories.ErrNotFound
	}

	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == uniqueViolation {
		return fmt.Errorf("%w: %s", repositories.ErrDuplicate, pgErr.ConstraintName)
	}

	return fmt.Errorf("postgres: %w", err)
}
