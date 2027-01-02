// Package finance keeps the ledger of the owner: it imports bank statements, classifies operations and sums them up.
package finance

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	financerepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/finance"
)

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service works with the ledger.
type Service interface {
	// Import adds the operations of a CSV statement and classifies the whole ledger again.
	Import(ctx context.Context, csv string) (entities.FinanceImportResult, error)
	GetSummary(ctx context.Context, period entities.FinanceRange) (entities.FinanceSummary, error)
	// GetTargetOperations returns the newest operations first.
	GetTargetOperations(ctx context.Context, target entities.FinanceTarget) ([]TargetOperation, error)
	// GetOperations returns the oldest operations first.
	GetOperations(ctx context.Context, period entities.FinanceRange) ([]entities.FinanceOperation, error)
	// ExportCSV returns the operations of GetOperations as a file.
	ExportCSV(ctx context.Context, period entities.FinanceRange) (string, error)
}

// TargetOperation is an operation with the merchant name from the summary.
type TargetOperation struct {
	entities.FinanceOperation

	Merchant string
}

// Transactor runs several writes as one.
type Transactor interface {
	DoInTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type service struct {
	repository financerepo.Repository
	transactor Transactor
	classifier *classifier
}

// New creates the service.
func New(repository financerepo.Repository, transactor Transactor, rules PersonalRules) Service {
	return &service{repository: repository, transactor: transactor, classifier: newClassifier(rules)}
}

func (s *service) Import(ctx context.Context, csv string) (entities.FinanceImportResult, error) {
	// An import classifies the whole ledger again. Without the rules it would turn own and family transfers into expenses.
	if !s.classifier.personal.IsConfigured() {
		return entities.FinanceImportResult{}, apperr.Unavailable(
			"Импорт выключен: на сервере не заданы личные правила (FINANCE_PERSONAL_RULES)",
		)
	}

	parsed, err := parseStatement(csv)
	if err != nil {
		return entities.FinanceImportResult{}, err
	}

	created := 0

	err = s.transactor.DoInTransaction(ctx, func(ctx context.Context) error {
		// Two imports at once would not see the operations of each other and would miss wash pairs.
		if err := s.repository.LockOperations(ctx); err != nil {
			return err
		}

		if created, err = s.repository.CreateOperations(ctx, parsed.operations); err != nil {
			return err
		}

		return s.classifyLedger(ctx)
	})
	if err != nil {
		return entities.FinanceImportResult{}, err
	}

	return entities.FinanceImportResult{
		Inserted:      created,
		Duplicates:    len(parsed.operations) - created,
		SkippedFailed: parsed.failed,
		BadRows:       parsed.bad,
	}, nil
}

func (s *service) classifyLedger(ctx context.Context) error {
	operations, err := s.repository.GetOperations(ctx, entities.FinanceRange{})
	if err != nil {
		return err
	}

	s.classifier.classify(operations)

	return s.repository.SaveClassification(ctx, operations)
}

func (s *service) GetSummary(ctx context.Context, period entities.FinanceRange) (entities.FinanceSummary, error) {
	operations, err := s.repository.GetOperations(ctx, entities.FinanceRange{})
	if err != nil {
		return entities.FinanceSummary{}, err
	}

	return summarize(operations, period, s.classifier.merchant), nil
}

func (s *service) GetTargetOperations(ctx context.Context, target entities.FinanceTarget) ([]TargetOperation, error) {
	operations, err := s.repository.GetTargetOperations(ctx, target)
	if err != nil {
		return nil, err
	}

	list := make([]TargetOperation, 0, len(operations))
	for _, operation := range operations {
		list = append(list, TargetOperation{FinanceOperation: operation, Merchant: s.classifier.merchant(operation.Description)})
	}

	return list, nil
}

func (s *service) GetOperations(ctx context.Context, period entities.FinanceRange) ([]entities.FinanceOperation, error) {
	return s.repository.GetOperations(ctx, period)
}

func (s *service) ExportCSV(ctx context.Context, period entities.FinanceRange) (string, error) {
	operations, err := s.repository.GetOperations(ctx, period)
	if err != nil {
		return "", err
	}

	return formatCSV(operations), nil
}
