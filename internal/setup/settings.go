package setup

import (
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/settings"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/handlers/settings"
)

func (c *container) registerSettings() error {
	return c.mount(api.Handlers{
		SettingsPublicGetHandler:             settings.NewSettingsPublicGetHandler(c.settingsService),
		AdminSettingsGetHandler:              settings.NewAdminSettingsGetHandler(c.settingsService),
		AdminSettingsPdCollectionPostHandler: settings.NewAdminSettingsPdCollectionPostHandler(c.settingsService, c.auditService),
		AdminSettingsAutoPublishPostHandler:  settings.NewAdminSettingsAutoPublishPostHandler(c.settingsService, c.auditService),
	})
}
