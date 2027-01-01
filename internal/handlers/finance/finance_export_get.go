package finance

import (
	"cmp"
	"context"
	"fmt"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/finance"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	financeservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/finance"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

const (
	formatCSV  = "csv"
	formatJSON = "json"
)

// FinanceExportGetHandler returns the operations of a period as a file.
type FinanceExportGetHandler struct {
	financeService financeservice.Service
}

// NewFinanceExportGetHandler creates the handler.
func NewFinanceExportGetHandler(financeService financeservice.Service) *FinanceExportGetHandler {
	return &FinanceExportGetHandler{financeService: financeService}
}

// Process handles GET /api/finance/export.
func (h *FinanceExportGetHandler) Process(
	ctx context.Context,
	request api.FinanceExportGetRequestObject,
) (api.FinanceExportGetResponseObject, error) {
	period, err := readRange(request.Params.From, request.Params.To)
	if err != nil {
		return nil, err
	}

	format := formatCSV
	if request.Params.Format != nil {
		format = utils.Value(request.Params.Format)
	}

	switch format {
	case formatCSV:
		return h.exportCSV(ctx, period)
	case formatJSON:
		return h.exportJSON(ctx, period)
	default:
		return nil, apperr.BadRequest(`format: Invalid option: expected one of "csv"|"json"`)
	}
}

func (h *FinanceExportGetHandler) exportCSV(
	ctx context.Context,
	period entities.FinanceRange,
) (api.FinanceExportGetResponseObject, error) {
	file, err := h.financeService.ExportCSV(ctx, period)
	if err != nil {
		return nil, err
	}

	header := requestctx.Header(ctx)
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Content-Disposition", fmt.Sprintf(
		`attachment; filename="finance-%s-%s.csv"`, cmp.Or(period.From, "all"), cmp.Or(period.To, "all"),
	))

	return api.FinanceExportGet200TextcsvCharsetUtf8Response{
		Body:          strings.NewReader(file),
		ContentLength: int64(len(file)),
	}, nil
}

func (h *FinanceExportGetHandler) exportJSON(
	ctx context.Context,
	period entities.FinanceRange,
) (api.FinanceExportGetResponseObject, error) {
	operations, err := h.financeService.GetOperations(ctx, period)
	if err != nil {
		return nil, err
	}

	list := make([]api.FinanceOperation, 0, len(operations))
	for _, operation := range operations {
		list = append(list, api.FinanceOperation{
			Id:           operation.ID,
			OpAt:         timestamp.New(operation.At),
			Ym:           operation.Month,
			PayDate:      operation.PayDate,
			Card:         operation.Card,
			Amount:       operation.Amount.Float(),
			Currency:     operation.Currency,
			BankCategory: operation.BankCategory,
			Mcc:          operation.MCC,
			Description:  operation.Description,
			Cashback:     operation.Cashback.Float(),
			Flow:         api.FinanceFlow(operation.Flow),
			Bucket:       operation.Bucket,
			IncomeSource: operation.IncomeSource,
		})
	}

	return api.FinanceExportGet200JSONResponse{Success: true, Data: api.FinanceOperations{Operations: list}}, nil
}
