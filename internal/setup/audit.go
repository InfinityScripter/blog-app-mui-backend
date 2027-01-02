package setup

import (
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/audit"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/handlers/audit"
)

func (c *container) registerAudit() error {
	return c.mount(api.Handlers{
		AdminAuditLogsGetHandler:    audit.NewAdminAuditLogsGetHandler(c.auditService),
		AdminAuditIngestPostHandler: audit.NewAdminAuditIngestPostHandler(c.auditService),
	})
}
