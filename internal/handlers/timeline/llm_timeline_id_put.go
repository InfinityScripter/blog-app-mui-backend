package timeline

import (
	"context"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/llmtimeline"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	timelineservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/timeline"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

const targetTypeTimelineModel = "llm_timeline_model"

// LlmTimelineIDPutHandler creates or replaces a timeline entry.
type LlmTimelineIDPutHandler struct {
	timelineService timelineservice.Service
	auditService    auditservice.Service
}

// NewLlmTimelineIDPutHandler creates the handler.
func NewLlmTimelineIDPutHandler(
	timelineService timelineservice.Service,
	auditService auditservice.Service,
) *LlmTimelineIDPutHandler {
	return &LlmTimelineIDPutHandler{timelineService: timelineService, auditService: auditService}
}

// Process handles PUT /api/llm-timeline/{id}.
func (h *LlmTimelineIDPutHandler) Process(
	ctx context.Context,
	request api.LlmTimelineIdPutRequestObject,
) (api.LlmTimelineIdPutResponseObject, error) {
	model, created, err := h.timelineService.SaveModel(ctx, newEntity(request.Id, request.Body))
	if err != nil {
		return nil, err
	}

	action := "llm_timeline_model.updated"
	if created {
		action = "llm_timeline_model.created"
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     action,
		TargetType: targetTypeTimelineModel,
		TargetID:   model.ID,
		Metadata:   map[string]any{"vendor": model.Vendor, "name": model.Name, "releaseDate": model.ReleaseDate},
	})

	response := api.SavedTimelineModelResponse{
		Success: true,
		Data:    api.SavedTimelineModel{Model: newTimelineModel(model), Created: created},
	}

	if created {
		return api.LlmTimelineIdPut201JSONResponse(response), nil
	}

	return api.LlmTimelineIdPut200JSONResponse(response), nil
}

func newEntity(id string, body *api.SaveTimelineModelRequest) entities.TimelineModel {
	capabilities := make([]string, 0, len(utils.Value(body.Capabilities)))
	for _, capability := range utils.Value(body.Capabilities) {
		capabilities = append(capabilities, strings.TrimSpace(capability))
	}

	return entities.TimelineModel{
		ID:            id,
		Slug:          body.Slug,
		Vendor:        strings.TrimSpace(body.Vendor),
		Name:          strings.TrimSpace(body.Name),
		ReleaseDate:   body.ReleaseDate,
		ContextTokens: utils.Int(body.ContextTokens),
		Params:        utils.TrimSpace(body.Params),
		Highlight:     strings.TrimSpace(body.Highlight),
		Description:   strings.TrimSpace(body.Description),
		Capabilities:  capabilities,
		SourceURL:     strings.TrimSpace(body.SourceUrl),
		WikiURL:       utils.TrimSpace(body.WikiUrl),
		FunFact:       utils.TrimSpace(body.FunFact),
	}
}
