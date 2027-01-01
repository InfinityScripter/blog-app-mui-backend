// Package timeline answers requests about the timeline of language models.
package timeline

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/llmtimeline"
	timelineservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/timeline"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

// LlmTimelineListGetHandler lists timeline entries.
type LlmTimelineListGetHandler struct {
	timelineService timelineservice.Service
}

// NewLlmTimelineListGetHandler creates the handler.
func NewLlmTimelineListGetHandler(timelineService timelineservice.Service) *LlmTimelineListGetHandler {
	return &LlmTimelineListGetHandler{timelineService: timelineService}
}

// Process handles GET /api/llm-timeline/list.
func (h *LlmTimelineListGetHandler) Process(
	ctx context.Context,
	_ api.LlmTimelineListGetRequestObject,
) (api.LlmTimelineListGetResponseObject, error) {
	models, err := h.timelineService.GetModels(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]api.TimelineModel, 0, len(models))
	for _, model := range models {
		list = append(list, newTimelineModel(model))
	}

	return api.LlmTimelineListGet200JSONResponse{Models: list}, nil
}

func newTimelineModel(model entities.TimelineModel) api.TimelineModel {
	return api.TimelineModel{
		Id:            model.ID,
		Slug:          model.Slug,
		Vendor:        model.Vendor,
		Name:          model.Name,
		ReleaseDate:   model.ReleaseDate,
		ContextTokens: model.ContextTokens,
		Params:        model.Params,
		Highlight:     model.Highlight,
		Description:   model.Description,
		Capabilities:  model.Capabilities,
		SourceUrl:     model.SourceURL,
		WikiUrl:       model.WikiURL,
		FunFact:       model.FunFact,
		CreatedAt:     timestamp.New(model.CreatedAt),
		UpdatedAt:     timestamp.New(model.UpdatedAt),
	}
}
