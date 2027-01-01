package setup

import (
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/changelog"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/handlers/changelog"
	changelogrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/changelog"
	changelogservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/changelog"
)

func (c *container) registerChangelog() error {
	service := changelogservice.New(changelogrepo.New(c.blogDB))

	return c.mount(api.Handlers{
		ChangelogListGetHandler: changelog.NewChangelogListGetHandler(service),
		ChangelogSlugGetHandler: changelog.NewChangelogSlugGetHandler(service),
		ChangelogNewPostHandler: changelog.NewChangelogNewPostHandler(service, c.auditService),
	})
}
