package finance

import (
	"cmp"
	"context"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/finance"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	financeservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/finance"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

const defaultFilename = "statement.csv"

// FinanceImportPostHandler adds a bank statement to the ledger.
type FinanceImportPostHandler struct {
	financeService financeservice.Service
	auditService   auditservice.Service
}

// NewFinanceImportPostHandler creates the handler.
func NewFinanceImportPostHandler(financeService financeservice.Service, auditService auditservice.Service) *FinanceImportPostHandler {
	return &FinanceImportPostHandler{financeService: financeService, auditService: auditService}
}

// Process handles POST /api/finance/import.
func (h *FinanceImportPostHandler) Process(
	ctx context.Context,
	request api.FinanceImportPostRequestObject,
) (api.FinanceImportPostResponseObject, error) {
	if request.Body.Csv == "" {
		return nil, apperr.BadRequest("csv: Пустой файл")
	}

	result, err := h.financeService.Import(ctx, request.Body.Csv)
	if err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     "finance.imported",
		TargetType: "finance_operations",
		TargetID:   cmp.Or(strings.TrimSpace(utils.Value(request.Body.Filename)), defaultFilename),
		Metadata: map[string]any{
			"inserted":      result.Inserted,
			"duplicates":    result.Duplicates,
			"skippedFailed": result.SkippedFailed,
			"badRows":       result.BadRows,
		},
	})

	return api.FinanceImportPost200JSONResponse{Success: true, Data: api.FinanceImportResult{
		Inserted:      result.Inserted,
		Duplicates:    result.Duplicates,
		SkippedFailed: result.SkippedFailed,
		BadRows:       result.BadRows,
	}}, nil
}
