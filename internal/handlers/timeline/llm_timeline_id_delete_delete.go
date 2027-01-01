package timeline

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/llmtimeline"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	timelineservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/timeline"
)

// LlmTimelineIDDeleteDeleteHandler removes a timeline entry.
type LlmTimelineIDDeleteDeleteHandler struct {
	timelineService timelineservice.Service
	auditService    auditservice.Service
}

// NewLlmTimelineIDDeleteDeleteHandler creates the handler.
func NewLlmTimelineIDDeleteDeleteHandler(
	timelineService timelineservice.Service,
	auditService auditservice.Service,
) *LlmTimelineIDDeleteDeleteHandler {
	return &LlmTimelineIDDeleteDeleteHandler{timelineService: timelineService, auditService: auditService}
}

// Process handles DELETE /api/llm-timeline/{id}/delete.
func (h *LlmTimelineIDDeleteDeleteHandler) Process(
	ctx context.Context,
	request api.LlmTimelineIdDeleteDeleteRequestObject,
) (api.LlmTimelineIdDeleteDeleteResponseObject, error) {
	if err := h.timelineService.DeleteModel(ctx, request.Id); err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     "llm_timeline_model.deleted",
		TargetType: targetTypeTimelineModel,
		TargetID:   request.Id,
	})

	return api.LlmTimelineIdDeleteDelete200JSONResponse{Success: true, Data: api.DeletedTimelineModel(request)}, nil
}
