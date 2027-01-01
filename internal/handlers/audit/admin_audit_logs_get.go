// Package audit answers requests about the audit trail.
package audit

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/audit"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// AdminAuditLogsGetHandler lists audit events.
type AdminAuditLogsGetHandler struct {
	auditService auditservice.Service
}

// NewAdminAuditLogsGetHandler creates the handler.
func NewAdminAuditLogsGetHandler(auditService auditservice.Service) *AdminAuditLogsGetHandler {
	return &AdminAuditLogsGetHandler{auditService: auditService}
}

// Process handles GET /api/admin/audit-logs.
func (h *AdminAuditLogsGetHandler) Process(
	ctx context.Context,
	request api.AdminAuditLogsGetRequestObject,
) (api.AdminAuditLogsGetResponseObject, error) {
	page, err := h.auditService.GetLogs(ctx, entities.AuditFilter{
		Action:     utils.Value(request.Params.Action),
		ActorID:    utils.Value(request.Params.ActorId),
		TargetType: utils.Value(request.Params.TargetType),
		Limit:      utils.Value(request.Params.Limit),
		Offset:     utils.Value(request.Params.Offset),
	})
	if err != nil {
		return nil, err
	}

	logs := make([]api.AuditLog, 0, len(page.Logs))

	for _, log := range page.Logs {
		logs = append(logs, api.AuditLog{
			Id:         log.ID,
			Action:     log.Action,
			ActorId:    log.ActorID,
			ActorRole:  log.ActorRole,
			TargetType: log.TargetType,
			TargetId:   log.TargetID,
			Metadata:   log.Metadata,
			Ip:         log.IP,
			RequestId:  log.RequestID,
			CreatedAt:  timestamp.New(log.CreatedAt),
		})
	}

	return api.AdminAuditLogsGet200JSONResponse{Logs: logs, Total: page.Total, Limit: page.Limit, Offset: page.Offset}, nil
}
