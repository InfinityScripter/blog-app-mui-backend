package finance

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/finance"
	financeservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/finance"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

const maxTargetLength = 120

// FinanceOperationsGetHandler lists the operations behind one number of the summary.
type FinanceOperationsGetHandler struct {
	financeService financeservice.Service
}

// NewFinanceOperationsGetHandler creates the handler.
func NewFinanceOperationsGetHandler(financeService financeservice.Service) *FinanceOperationsGetHandler {
	return &FinanceOperationsGetHandler{financeService: financeService}
}

// Process handles GET /api/finance/operations.
func (h *FinanceOperationsGetHandler) Process(
	ctx context.Context,
	request api.FinanceOperationsGetRequestObject,
) (api.FinanceOperationsGetResponseObject, error) {
	target, err := readTarget(request.Params)
	if err != nil {
		return nil, err
	}

	operations, err := h.financeService.GetTargetOperations(ctx, target)
	if err != nil {
		return nil, err
	}

	list := make([]api.FinanceTargetOperation, 0, len(operations))
	for _, operation := range operations {
		list = append(list, api.FinanceTargetOperation{
			Id:           operation.ID,
			OpAt:         timestamp.New(operation.At),
			Merchant:     operation.Merchant,
			Description:  operation.Description,
			Amount:       operation.Amount.Float(),
			Card:         operation.Card,
			Mcc:          operation.MCC,
			BankCategory: operation.BankCategory,
			Cashback:     operation.Cashback.Float(),
		})
	}

	return api.FinanceOperationsGet200JSONResponse{Success: true, Data: api.FinanceTargetOperations{Operations: list}}, nil
}

func readTarget(params api.FinanceOperationsGetParams) (entities.FinanceTarget, error) {
	period, err := readRange(params.From, params.To)
	if err != nil {
		return entities.FinanceTarget{}, err
	}

	if (params.Bucket == nil) == (params.Source == nil) {
		return entities.FinanceTarget{}, apperr.BadRequest("Нужна либо категория расходов (bucket), либо источник дохода (source)")
	}

	if params.Bucket != nil {
		bucket, err := readName("bucket", *params.Bucket)

		return entities.FinanceTarget{Bucket: bucket, Range: period}, err
	}

	source, err := readName("source", *params.Source)

	return entities.FinanceTarget{IncomeSource: source, Range: period}, err
}

func readName(parameter, value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || utf8.RuneCountInString(value) > maxTargetLength {
		return "", apperr.BadRequest(parameter + ": Ожидается название от 1 до 120 символов")
	}

	return value, nil
}
