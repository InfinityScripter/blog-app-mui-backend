package finance_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/finance"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres/postgrestest"
)

func operation(at time.Time, amount entities.Kopecks, description string) entities.FinanceOperation {
	return entities.FinanceOperation{
		At: at, Month: at.Format("2006-01"), Amount: amount, Currency: "RUB", Description: description, Cashback: 1,
	}
}

func descriptions(operations []entities.FinanceOperation) []string {
	list := make([]string, 0, len(operations))
	for _, operation := range operations {
		list = append(list, operation.Description)
	}

	return list
}

func TestRepository(t *testing.T) {
	ctx := t.Context()
	repository := finance.New(postgrestest.New(t, postgrestest.Blog))
	june := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	july := time.Date(2026, 7, 15, 12, 0, 0, 0, time.UTC)

	// A statement may repeat an operation itself, and the next one overlaps with it.
	created, err := repository.CreateOperations(ctx, []entities.FinanceOperation{
		operation(june, -1_157_30, "лавка"), operation(june, -1_157_30, "лавка"), operation(july, 29, "вклад"),
	})
	require.NoError(t, err)
	require.Equal(t, 2, created)

	created, err = repository.CreateOperations(ctx, []entities.FinanceOperation{
		operation(july, 29, "вклад"), operation(july.Add(time.Second), 30, "вклад"),
	})
	require.NoError(t, err)
	require.Equal(t, 1, created)

	created, err = repository.CreateOperations(ctx, nil)
	require.NoError(t, err)
	require.Zero(t, created)

	all, err := repository.GetOperations(ctx, entities.FinanceRange{})
	require.NoError(t, err)
	require.Equal(t, []string{"лавка", "вклад", "вклад"}, descriptions(all))
	require.Equal(t, entities.Kopecks(-1_157_30), all[0].Amount)
	require.Equal(t, entities.Kopecks(1), all[0].Cashback)
	require.Equal(t, june, all[0].At.UTC())

	for period, want := range map[entities.FinanceRange]int{
		{From: "2026-07"}:                2,
		{To: "2026-06"}:                  1,
		{From: "2026-06", To: "2026-07"}: 3,
		{From: "2026-08"}:                0,
	} {
		list, err := repository.GetOperations(ctx, period)
		require.NoError(t, err)
		require.Len(t, list, want)
	}

	all[0].Flow, all[0].Bucket = entities.FinanceFlowExpense, "Сбережения"
	all[1].Flow, all[1].IncomeSource = entities.FinanceFlowIncome, "Сбережения"
	all[2].Flow, all[2].IncomeSource = entities.FinanceFlowIncome, "Сбережения"
	require.NoError(t, repository.SaveClassification(ctx, all))

	income, err := repository.GetTargetOperations(ctx, entities.FinanceTarget{IncomeSource: "Сбережения"})
	require.NoError(t, err)
	require.Equal(t, []entities.FinanceOperation{all[2], all[1]}, income)

	expenses, err := repository.GetTargetOperations(ctx, entities.FinanceTarget{
		Bucket: "Сбережения", Range: entities.FinanceRange{From: "2026-06", To: "2026-06"},
	})
	require.NoError(t, err)
	require.Equal(t, []entities.FinanceOperation{all[0]}, expenses)
}
