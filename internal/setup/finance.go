package setup

import (
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/finance"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/handlers/finance"
	financerepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/finance"
	financeservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/finance"
)

func (c *container) registerFinance() error {
	rules, err := financeservice.ParsePersonalRules(c.config.Finance.PersonalRules)
	if err != nil {
		return err
	}

	if !rules.IsConfigured() {
		c.logger.Warn("FINANCE_PERSONAL_RULES is not set, the import of bank statements answers 503")
	}

	service := financeservice.New(financerepo.New(c.blogDB), c.blogDB, rules)

	return c.mount(api.Handlers{
		FinanceImportPostHandler:    finance.NewFinanceImportPostHandler(service, c.auditService),
		FinanceSummaryGetHandler:    finance.NewFinanceSummaryGetHandler(service),
		FinanceOperationsGetHandler: finance.NewFinanceOperationsGetHandler(service),
		FinanceExportGetHandler:     finance.NewFinanceExportGetHandler(service),
	})
}
