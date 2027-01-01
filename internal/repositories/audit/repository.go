// Package audit stores the trail of business actions.
package audit

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

var (
	//go:embed queries/create_log.sql
	createLogQuery string
	//go:embed queries/count_logs.sql
	countLogsQuery string
	//go:embed queries/get_logs.sql
	getLogsQuery string
)

//go:generate go tool mockgen -source=repository.go -destination=mocks/repository.go -package=mocks

// Repository stores audit events.
type Repository interface {
	CreateLog(ctx context.Context, log entities.AuditLog) error
	// GetLogs returns one page, the newest events first, and the number of all events for the filter.
	GetLogs(ctx context.Context, filter entities.AuditFilter) ([]entities.AuditLog, int, error)
}

type repository struct {
	db *postgres.DB
}

// New creates the repository.
func New(db *postgres.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CreateLog(ctx context.Context, log entities.AuditLog) error {
	_, err := postgres.Exec(ctx, r.db, createLogQuery, pgx.NamedArgs{
		"id":          log.ID,
		"action":      log.Action,
		"actor_id":    log.ActorID,
		"actor_role":  log.ActorRole,
		"target_type": log.TargetType,
		"target_id":   log.TargetID,
		"metadata":    log.Metadata,
		"ip":          log.IP,
		"request_id":  log.RequestID,
	})
	if err != nil {
		return fmt.Errorf("audit repository: create log: %w", err)
	}

	return nil
}

func (r *repository) GetLogs(ctx context.Context, filter entities.AuditFilter) ([]entities.AuditLog, int, error) {
	args := pgx.NamedArgs{
		"action":      filter.Action,
		"actor_id":    filter.ActorID,
		"target_type": filter.TargetType,
		"limit":       filter.Limit,
		"offset":      filter.Offset,
	}

	total, err := postgres.Value[int](ctx, r.db, countLogsQuery, args)
	if err != nil {
		return nil, 0, fmt.Errorf("audit repository: count logs: %w", err)
	}

	logs, err := postgres.Select[entities.AuditLog](ctx, r.db, getLogsQuery, args)
	if err != nil {
		return nil, 0, fmt.Errorf("audit repository: get logs: %w", err)
	}

	return logs, total, nil
}
