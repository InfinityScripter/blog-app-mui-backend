package settings

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/settings"
	settingsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/settings"
)

// AdminSettingsGetHandler shows all flags.
type AdminSettingsGetHandler struct {
	settingsService settingsservice.Service
}

// NewAdminSettingsGetHandler creates the handler.
func NewAdminSettingsGetHandler(settingsService settingsservice.Service) *AdminSettingsGetHandler {
	return &AdminSettingsGetHandler{settingsService: settingsService}
}

// Process handles GET /api/admin/settings.
func (h *AdminSettingsGetHandler) Process(
	ctx context.Context,
	_ api.AdminSettingsGetRequestObject,
) (api.AdminSettingsGetResponseObject, error) {
	flags, err := h.settingsService.GetFlags(ctx)
	if err != nil {
		return nil, err
	}

	return api.AdminSettingsGet200JSONResponse{
		Success: true,
		Data: api.Settings{Flags: api.Flags{
			PdCollection:        flags[entities.FlagPdCollection],
			DogsBooking:         flags[entities.FlagDogsBooking],
			AutoPublishReleases: flags[entities.FlagAutoPublishReleases],
			AutoPublishNews:     flags[entities.FlagAutoPublishNews],
			AutoPublishTimeline: flags[entities.FlagAutoPublishTimeline],
			AutoPublishChannels: flags[entities.FlagAutoPublishChannels],
		}},
	}, nil
}
