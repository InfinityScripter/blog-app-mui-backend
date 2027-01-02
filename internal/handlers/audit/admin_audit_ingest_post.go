package audit

import (
	"context"
	"encoding/json"
	"slices"
	"unicode/utf8"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/audit"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

const (
	// maxMetadataLength protects the table from a broken bot.
	maxMetadataLength = 4000
	defaultTargetType = "post"
)

// AdminAuditIngestPostHandler saves events of the news bot.
type AdminAuditIngestPostHandler struct {
	auditService auditservice.Service
}

// NewAdminAuditIngestPostHandler creates the handler.
func NewAdminAuditIngestPostHandler(auditService auditservice.Service) *AdminAuditIngestPostHandler {
	return &AdminAuditIngestPostHandler{auditService: auditService}
}

// Process handles POST /api/admin/audit/ingest.
func (h *AdminAuditIngestPostHandler) Process(
	ctx context.Context,
	request api.AdminAuditIngestPostRequestObject,
) (api.AdminAuditIngestPostResponseObject, error) {
	action := utils.Value(request.Body.Action)
	if !slices.Contains(botActions(), action) {
		return nil, apperr.BadRequest("action is required and must be an allowed bot event")
	}

	metadata := utils.Value(request.Body.Metadata)

	size, err := json.Marshal(metadata)
	if err != nil {
		return nil, err
	}

	if utf8.RuneCount(size) > maxMetadataLength {
		return nil, apperr.BadRequest("metadata is too large")
	}

	targetType := utils.Value(request.Body.TargetType)
	if targetType == "" {
		targetType = defaultTargetType
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     action,
		TargetType: targetType,
		TargetID:   utils.Value(request.Body.TargetId),
		Metadata:   metadata,
	})

	return api.AdminAuditIngestPost200JSONResponse{Success: true, Data: api.AuditIngestResult{Recorded: true}}, nil
}

// botActions is the allow-list: a stolen service token must not write any event into the trail.
func botActions() []string {
	return []string{"bot.relevance_dropped", "bot.relevance_shadow_dropped", "bot.relevance_kept"}
}
