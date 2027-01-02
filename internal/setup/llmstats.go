package setup

import (
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/llmstats"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/handlers/llmstats"
	llmstatsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/llmstats"
	llmstatsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/llmstats"
)

func (c *container) registerLlmstats() error {
	statsService := llmstatsservice.New(llmstatsrepo.New(c.blogDB))

	return c.mount(api.Handlers{
		AdminLlmStatsSnapshotGetHandler:  llmstats.NewAdminLlmStatsSnapshotGetHandler(statsService),
		AdminLlmStatsSnapshotPostHandler: llmstats.NewAdminLlmStatsSnapshotPostHandler(statsService, c.auditService),
	})
}
