package finance

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	financerepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/finance"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/finance/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres/postgrestest"
)

const (
	statementHeader = "Дата операции;Сумма операции;Категория;Описание\n"
	outgoing        = "04.07.2026 10:00:00;-5000,00;Переводы;Ольга К."
	incoming        = "04.07.2026 10:02:00;5000,00;Переводы;Ольга К."
)

type insideTransaction struct{}

// stubTransactor marks the context, so a mock can tell a call inside the transaction.
type stubTransactor struct{}

func (stubTransactor) DoInTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(context.WithValue(ctx, insideTransaction{}, true))
}

func configuredRules(t *testing.T) PersonalRules {
	t.Helper()

	rules, err := ParsePersonalRules("{}")
	require.NoError(t, err)

	return rules
}

func TestImportLocksTheLedgerFirst(t *testing.T) {
	repository := mocks.NewMockRepository(gomock.NewController(t))
	inside := gomock.Cond(func(ctx context.Context) bool { return ctx.Value(insideTransaction{}) != nil })
	stored := []entities.FinanceOperation{{ID: "old", Amount: -100}, {ID: "new", Amount: -200}}

	gomock.InOrder(
		repository.EXPECT().LockOperations(inside).Return(nil),
		repository.EXPECT().CreateOperations(inside, gomock.Len(2)).Return(1, nil),
		repository.EXPECT().GetOperations(inside, entities.FinanceRange{}).Return(stored, nil),
		repository.EXPECT().SaveClassification(inside, []entities.FinanceOperation{
			{ID: "old", Amount: -100, Flow: flowExpense, Bucket: bucketOther},
			{ID: "new", Amount: -200, Flow: flowExpense, Bucket: bucketOther},
		}).Return(nil),
	)

	result, err := New(repository, stubTransactor{}, configuredRules(t)).
		Import(t.Context(), statementHeader+outgoing+"\n"+incoming)

	require.NoError(t, err)
	require.Equal(t, entities.FinanceImportResult{Inserted: 1, Duplicates: 1}, result)
}

func TestImportWithoutRulesDoesNotTouchTheLedger(t *testing.T) {
	// The mock fails the test on any call.
	repository := mocks.NewMockRepository(gomock.NewController(t))

	_, err := New(repository, stubTransactor{}, PersonalRules{}).Import(t.Context(), statementHeader)

	failure, ok := errors.AsType[*apperr.Error](err)
	require.True(t, ok)
	require.Equal(t, 503, failure.Status)
}

var errClassification = errors.New("classification failed")

type brokenClassification struct{ financerepo.Repository }

func (brokenClassification) SaveClassification(context.Context, []entities.FinanceOperation) error {
	return errClassification
}

func TestImportKeepsNothingWhenClassificationFails(t *testing.T) {
	db := postgrestest.New(t, postgrestest.Blog)
	repository := financerepo.New(db)

	_, err := New(brokenClassification{repository}, db, configuredRules(t)).Import(t.Context(), statementHeader+outgoing)
	require.ErrorIs(t, err, errClassification)

	operations, err := repository.GetOperations(t.Context(), entities.FinanceRange{})
	require.NoError(t, err)
	require.Empty(t, operations)
}

// The first import has one half of a wash pair and is not finished yet. The second one must wait for it to see the pair.
func TestImportWaitsForAnotherImport(t *testing.T) {
	db := postgrestest.New(t, postgrestest.Blog)
	repository := financerepo.New(db)
	service := New(repository, db, configuredRules(t))
	second := make(chan error, 1)

	err := db.DoInTransaction(t.Context(), func(ctx context.Context) error {
		first, err := parseStatement(statementHeader + outgoing)
		require.NoError(t, err)

		_, err = repository.CreateOperations(ctx, first.operations)
		require.NoError(t, err)

		go func() {
			_, err := service.Import(t.Context(), statementHeader+incoming)
			second <- err
		}()

		require.Eventually(t, func() bool { return len(second) > 0 || isWaitingForLock(t, db) }, 10*time.Second, 10*time.Millisecond)

		return nil
	})
	require.NoError(t, err)
	require.NoError(t, <-second)

	operations, err := repository.GetOperations(t.Context(), entities.FinanceRange{})
	require.NoError(t, err)
	require.Len(t, operations, 2)
	require.Equal(t, flowWash, operations[0].Flow)
	require.Equal(t, flowWash, operations[1].Flow)
}

func isWaitingForLock(t *testing.T, db *postgres.DB) bool {
	t.Helper()

	waiting, err := postgres.Value[bool](t.Context(), db,
		"SELECT EXISTS (SELECT FROM pg_locks WHERE relation = 'finance_operations'::REGCLASS AND NOT granted)", nil)

	return err == nil && waiting
}
