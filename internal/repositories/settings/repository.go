// Package settings stores feature flags in the app_settings table.
package settings

import (
	"context"
	_ "embed"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

var (
	//go:embed queries/get_flag.sql
	getFlagQuery string
	//go:embed queries/save_flag.sql
	saveFlagQuery string
)

//go:generate go tool mockgen -source=repository.go -destination=mocks/repository.go -package=mocks

// Repository stores feature flags.
type Repository interface {
	// GetFlag returns repositories.ErrNotFound when nobody has saved the flag yet.
	GetFlag(ctx context.Context, flag entities.Flag) (bool, error)
	SaveFlag(ctx context.Context, flag entities.Flag, enabled bool) error
}

type repository struct {
	db *postgres.DB
}

// New creates the repository.
func New(db *postgres.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetFlag(ctx context.Context, flag entities.Flag) (bool, error) {
	value, err := postgres.Value[string](ctx, r.db, getFlagQuery, pgx.NamedArgs{"key": flag})
	if err != nil {
		return false, fmt.Errorf("settings repository: get flag: %w", err)
	}

	return value == "true", nil
}

func (r *repository) SaveFlag(ctx context.Context, flag entities.Flag, enabled bool) error {
	_, err := postgres.Exec(ctx, r.db, saveFlagQuery, pgx.NamedArgs{"key": flag, "value": strconv.FormatBool(enabled)})
	if err != nil {
		return fmt.Errorf("settings repository: save flag: %w", err)
	}

	return nil
}
