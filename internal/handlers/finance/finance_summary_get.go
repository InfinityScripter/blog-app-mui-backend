package finance

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/finance"
	financeservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/finance"
)

// FinanceSummaryGetHandler sums up the ledger.
type FinanceSummaryGetHandler struct {
	financeService financeservice.Service
}

// NewFinanceSummaryGetHandler creates the handler.
func NewFinanceSummaryGetHandler(financeService financeservice.Service) *FinanceSummaryGetHandler {
	return &FinanceSummaryGetHandler{financeService: financeService}
}

// Process handles GET /api/finance/summary.
func (h *FinanceSummaryGetHandler) Process(
	ctx context.Context,
	request api.FinanceSummaryGetRequestObject,
) (api.FinanceSummaryGetResponseObject, error) {
	period, err := readRange(request.Params.From, request.Params.To)
	if err != nil {
		return nil, err
	}

	summary, err := h.financeService.GetSummary(ctx, period)
	if err != nil {
		return nil, err
	}

	return api.FinanceSummaryGet200JSONResponse{Success: true, Data: toSummary(summary)}, nil
}

func toSummary(summary entities.FinanceSummary) api.FinanceSummary {
	result := api.FinanceSummary{
		Range:    api.FinanceRange{From: optional(summary.Range.From), To: optional(summary.Range.To)},
		Months:   make([]api.FinanceMonth, 0, len(summary.Months)),
		Coverage: make([]api.FinanceCoverage, 0, len(summary.Months)),
		Totals: api.FinanceTotals{
			Income:  summary.Income.Float(),
			Expense: summary.Expense.Float(),
			Saved:   (summary.Income - summary.Expense).Float(),
		},
		IncomeBySource: make([]api.FinanceIncomeSource, 0, len(summary.IncomeSources)),
		Buckets:        make([]api.FinanceBucket, 0, len(summary.Buckets)),
		Subscriptions:  make([]api.FinanceSubscription, 0, len(summary.Subscriptions)),
		InternalVolume: summary.InternalVolume.Float(),
		WashVolume:     summary.WashVolume.Float(),
	}

	for _, month := range summary.Months {
		result.Months = append(result.Months, api.FinanceMonth{
			Ym:      month.Month,
			Income:  month.Income.Float(),
			Expense: month.Expense.Float(),
		})
		result.Coverage = append(result.Coverage, api.FinanceCoverage{Ym: month.Month, Count: month.Operations})
	}

	for _, source := range summary.IncomeSources {
		result.IncomeBySource = append(result.IncomeBySource, api.FinanceIncomeSource{
			Source: source.Name,
			Total:  source.Total.Float(),
			Payers: toMerchants(source.Merchants),
		})
	}

	for _, bucket := range summary.Buckets {
		result.Buckets = append(result.Buckets, api.FinanceBucket{
			Bucket:    bucket.Name,
			Total:     bucket.Total.Float(),
			Merchants: toMerchants(bucket.Merchants),
		})
	}

	for _, subscription := range summary.Subscriptions {
		result.Subscriptions = append(result.Subscriptions, api.FinanceSubscription{
			Name:        subscription.Name,
			Average:     subscription.Average,
			MonthsCount: subscription.Months,
			Total:       subscription.Total.Float(),
		})
	}

	return result
}

func toMerchants(merchants []entities.FinanceMerchant) []api.FinanceMerchant {
	list := make([]api.FinanceMerchant, 0, len(merchants))
	for _, merchant := range merchants {
		list = append(list, api.FinanceMerchant{Name: merchant.Name, Total: merchant.Total.Float(), Count: merchant.Count})
	}

	return list
}

func optional(text string) *string {
	if text == "" {
		return nil
	}

	return &text
}
