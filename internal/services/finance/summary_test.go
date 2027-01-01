package finance

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

func expense(month, description string, amount entities.Kopecks) entities.FinanceOperation {
	return entities.FinanceOperation{Month: month, Description: description, Amount: -amount, Flow: flowExpense, Bucket: "Остальное"}
}

func sameName(description string) string { return description }

func TestSummarizeEmptyLedger(t *testing.T) {
	summary := summarize(nil, entities.FinanceRange{From: "2026-01"}, sameName)

	require.Equal(t, entities.FinanceRange{From: "2026-01"}, summary.Range)
	require.Empty(t, summary.Months)
	require.Empty(t, summary.Buckets)
}

func TestSummarizeDefaultRange(t *testing.T) {
	operations := make([]entities.FinanceOperation, 0, 14)
	for i := range 14 {
		// Months without operations do not count, so the years may have gaps.
		operations = append(operations, expense(fmt.Sprintf("%d-01", 2010+i), "Лавка", 1_00))
	}

	summary := summarize(operations, entities.FinanceRange{}, sameName)

	require.Equal(t, entities.FinanceRange{From: "2012-01", To: "2023-01"}, summary.Range)
	require.Len(t, summary.Months, 14)
	require.Equal(t, entities.Kopecks(12_00), summary.Expense)
}

func TestSummarizeExactSums(t *testing.T) {
	operations := make([]entities.FinanceOperation, 1000)
	for i := range operations {
		operations[i] = expense("2026-01", "Лавка", 10)
	}

	require.InDelta(t, 100.0, summarize(operations, entities.FinanceRange{}, sameName).Expense.Float(), 0)
}

func TestSummarizeRefunds(t *testing.T) {
	summary := summarize([]entities.FinanceOperation{
		expense("2026-01", "Лавка", 100_00),
		expense("2026-01", "ЛАВКА", -30_00),
		expense("2026-01", "Киоск", 20_00),
		expense("2026-01", "Киоск", -20_00),
		{Month: "2026-01", Description: "Туры", Amount: -5_00, Flow: flowExpense, Bucket: "Путешествия"},
		{Month: "2026-01", Description: "Туры", Amount: 5_00, Flow: flowExpense, Bucket: "Путешествия"},
	}, entities.FinanceRange{}, sameName)

	require.Equal(t, []entities.FinanceGroup{{
		Name:      "Остальное",
		Total:     70_00,
		Merchants: []entities.FinanceMerchant{{Name: "Лавка", Total: 70_00, Count: 1}},
	}}, summary.Buckets)
}

func TestSummarizeEqualTotalsKeepOrder(t *testing.T) {
	summary := summarize([]entities.FinanceOperation{
		expense("2026-01", "Б", 5_00), expense("2026-01", "А", 5_00), expense("2026-01", "В", 9_00),
	}, entities.FinanceRange{}, sameName)

	names := make([]string, 0, 3)
	for _, merchant := range summary.Buckets[0].Merchants {
		names = append(names, merchant.Name)
	}

	require.Equal(t, []string{"В", "Б", "А"}, names)
}

func TestSummarizeSubscriptions(t *testing.T) {
	monthly := func(name string, amounts ...entities.Kopecks) []entities.FinanceOperation {
		operations := make([]entities.FinanceOperation, 0, len(amounts))
		for i, amount := range amounts {
			operations = append(operations, expense(fmt.Sprintf("2026-%02d", i+1), name, amount))
		}

		return operations
	}

	cases := []struct {
		name    string
		amounts []entities.Kopecks
		want    []entities.FinanceSubscription
	}{
		{"steady", []entities.Kopecks{99_50, 99_50, 99_50, 99_50, 99_50, 99_50}, []entities.FinanceSubscription{
			{Name: "steady", Average: 100, Months: 6, Total: 597_00},
		}},
		{"almost steady", []entities.Kopecks{100_00, 100_00, 100_00, 100_00, 100_00, 124_00}, []entities.FinanceSubscription{
			{Name: "almost steady", Average: 104, Months: 6, Total: 624_00},
		}},
		{"price changes by a quarter", []entities.Kopecks{90_00, 90_00, 90_00, 90_00, 115_00, 125_00}, nil},
		{"too few months", []entities.Kopecks{100_00, 100_00, 100_00, 100_00, 100_00}, nil},
		{"a trifle", []entities.Kopecks{50_00, 50_00, 50_00, 50_00, 50_00, 50_00}, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			summary := summarize(monthly(tc.name, tc.amounts...), entities.FinanceRange{}, sameName)

			require.ElementsMatch(t, tc.want, summary.Subscriptions)
		})
	}
}
