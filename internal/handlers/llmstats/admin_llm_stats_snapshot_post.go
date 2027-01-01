package llmstats

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/llmstats"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	llmstatsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/llmstats"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

// AdminLlmStatsSnapshotPostHandler replaces the bundle.
type AdminLlmStatsSnapshotPostHandler struct {
	statsService llmstatsservice.Service
	auditService auditservice.Service
}

// NewAdminLlmStatsSnapshotPostHandler creates the handler.
func NewAdminLlmStatsSnapshotPostHandler(
	statsService llmstatsservice.Service,
	auditService auditservice.Service,
) *AdminLlmStatsSnapshotPostHandler {
	return &AdminLlmStatsSnapshotPostHandler{statsService: statsService, auditService: auditService}
}

// Process handles POST /api/admin/llm-stats/snapshot.
func (h *AdminLlmStatsSnapshotPostHandler) Process(
	ctx context.Context,
	request api.AdminLlmStatsSnapshotPostRequestObject,
) (api.AdminLlmStatsSnapshotPostResponseObject, error) {
	moment, err := h.statsService.SaveSnapshot(ctx, *request.Body)
	if err != nil {
		return nil, err
	}

	pushedAt := timestamp.New(moment)

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     "llm_stats.snapshot_pushed",
		TargetType: "llm_stats",
		Metadata:   map[string]any{"pushedAt": pushedAt},
	})

	return api.AdminLlmStatsSnapshotPost201JSONResponse{
		Success: true,
		Message: "Снапшот сохранён",
		Data:    api.SavedSnapshot{PushedAt: pushedAt},
	}, nil
}
