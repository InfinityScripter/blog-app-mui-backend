package setup

import (
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/llmtimeline"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/handlers/timeline"
	timelinerepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/timeline"
	timelineservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/timeline"
)

func (c *container) registerTimeline() error {
	service := timelineservice.New(timelinerepo.New(c.blogDB))

	return c.mount(api.Handlers{
		LlmTimelineListGetHandler:        timeline.NewLlmTimelineListGetHandler(service),
		LlmTimelineIdPutHandler:          timeline.NewLlmTimelineIDPutHandler(service, c.auditService),
		LlmTimelineIdDeleteDeleteHandler: timeline.NewLlmTimelineIDDeleteDeleteHandler(service, c.auditService),
	})
}
