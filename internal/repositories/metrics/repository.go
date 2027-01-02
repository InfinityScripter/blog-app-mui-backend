// Package metrics asks PostgreSQL about itself.
package metrics

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

//go:embed queries/get_database_metrics.sql
var getDatabaseMetricsQuery string

//go:generate go tool mockgen -source=repository.go -destination=mocks/repository.go -package=mocks

// Repository measures the database.
type Repository interface {
	GetDatabaseMetrics(ctx context.Context) (entities.DatabaseMetrics, error)
}

type repository struct {
	db *postgres.DB
}

// New creates the repository.
func New(db *postgres.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetDatabaseMetrics(ctx context.Context) (entities.DatabaseMetrics, error) {
	metrics, err := postgres.Get[entities.DatabaseMetrics](ctx, r.db, getDatabaseMetricsQuery, nil)
	if err != nil {
		return metrics, fmt.Errorf("metrics repository: get database metrics: %w", err)
	}

	return metrics, nil
}
