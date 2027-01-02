// Package finance stores the ledger of bank operations.
package finance

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

var (
	//go:embed queries/lock_operations.sql
	lockOperationsQuery string
	//go:embed queries/create_operations.sql
	createOperationsQuery string
	//go:embed queries/get_operations.sql
	getOperationsQuery string
	//go:embed queries/get_target_operations.sql
	getTargetOperationsQuery string
	//go:embed queries/save_classification.sql
	saveClassificationQuery string
)

//go:generate go tool mockgen -source=repository.go -destination=mocks/repository.go -package=mocks

// Repository stores bank operations.
type Repository interface {
	// LockOperations lets only one transaction at a time change the ledger. Reads do not wait.
	LockOperations(ctx context.Context) error
	// CreateOperations skips operations that the ledger already has and returns the number of new ones.
	CreateOperations(ctx context.Context, operations []entities.FinanceOperation) (int, error)
	// GetOperations returns the oldest operations first.
	GetOperations(ctx context.Context, period entities.FinanceRange) ([]entities.FinanceOperation, error)
	// GetTargetOperations returns the newest operations first.
	GetTargetOperations(ctx context.Context, target entities.FinanceTarget) ([]entities.FinanceOperation, error)
	// SaveClassification updates only the flow, the bucket and the income source.
	SaveClassification(ctx context.Context, operations []entities.FinanceOperation) error
}

type repository struct {
	db *postgres.DB
}

// New creates the repository.
func New(db *postgres.DB) Repository {
	return &repository{db: db}
}

func (r *repository) LockOperations(ctx context.Context) error {
	if _, err := postgres.Exec(ctx, r.db, lockOperationsQuery, nil); err != nil {
		return fmt.Errorf("finance repository: lock operations: %w", err)
	}

	return nil
}

func (r *repository) CreateOperations(ctx context.Context, operations []entities.FinanceOperation) (int, error) {
	created, err := postgres.Exec(ctx, r.db, createOperationsQuery, pgx.NamedArgs{
		"op_at":         column(operations, func(o entities.FinanceOperation) time.Time { return o.At }),
		"ym":            column(operations, func(o entities.FinanceOperation) string { return o.Month }),
		"pay_date":      column(operations, func(o entities.FinanceOperation) string { return o.PayDate }),
		"card":          column(operations, func(o entities.FinanceOperation) string { return o.Card }),
		"amount":        column(operations, func(o entities.FinanceOperation) int64 { return int64(o.Amount) }),
		"currency":      column(operations, func(o entities.FinanceOperation) string { return o.Currency }),
		"bank_category": column(operations, func(o entities.FinanceOperation) string { return o.BankCategory }),
		"mcc":           column(operations, func(o entities.FinanceOperation) string { return o.MCC }),
		"description":   column(operations, func(o entities.FinanceOperation) string { return o.Description }),
		"cashback":      column(operations, func(o entities.FinanceOperation) int64 { return int64(o.Cashback) }),
	})
	if err != nil {
		return 0, fmt.Errorf("finance repository: create operations: %w", err)
	}

	return int(created), nil
}

func (r *repository) GetOperations(ctx context.Context, period entities.FinanceRange) ([]entities.FinanceOperation, error) {
	operations, err := postgres.Select[entities.FinanceOperation](ctx, r.db, getOperationsQuery, pgx.NamedArgs{
		"from": period.From,
		"to":   period.To,
	})
	if err != nil {
		return nil, fmt.Errorf("finance repository: get operations: %w", err)
	}

	return operations, nil
}

func (r *repository) GetTargetOperations(ctx context.Context, target entities.FinanceTarget) ([]entities.FinanceOperation, error) {
	operations, err := postgres.Select[entities.FinanceOperation](ctx, r.db, getTargetOperationsQuery, pgx.NamedArgs{
		"bucket":        target.Bucket,
		"income_source": target.IncomeSource,
		"from":          target.Range.From,
		"to":            target.Range.To,
	})
	if err != nil {
		return nil, fmt.Errorf("finance repository: get target operations: %w", err)
	}

	return operations, nil
}

func (r *repository) SaveClassification(ctx context.Context, operations []entities.FinanceOperation) error {
	_, err := postgres.Exec(ctx, r.db, saveClassificationQuery, pgx.NamedArgs{
		"id":            column(operations, func(o entities.FinanceOperation) string { return o.ID }),
		"flow":          column(operations, func(o entities.FinanceOperation) string { return string(o.Flow) }),
		"bucket":        column(operations, func(o entities.FinanceOperation) string { return o.Bucket }),
		"income_source": column(operations, func(o entities.FinanceOperation) string { return o.IncomeSource }),
	})
	if err != nil {
		return fmt.Errorf("finance repository: save classification: %w", err)
	}

	return nil
}

// column collects one field of all operations. Arrays keep a large statement in one query.
func column[T any](operations []entities.FinanceOperation, field func(entities.FinanceOperation) T) []T {
	values := make([]T, len(operations))
	for i, operation := range operations {
		values[i] = field(operation)
	}

	return values
}
