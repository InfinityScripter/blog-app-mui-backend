package dogs

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	settingsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/settings"
)

// DogsAdminSettingsGetHandler shows the flags of the booking site. The flags of the blog are none of its business.
type DogsAdminSettingsGetHandler struct {
	settingsService settingsservice.Service
}

// NewDogsAdminSettingsGetHandler creates the handler.
func NewDogsAdminSettingsGetHandler(settingsService settingsservice.Service) *DogsAdminSettingsGetHandler {
	return &DogsAdminSettingsGetHandler{settingsService: settingsService}
}

// Process handles GET /api/dogs/admin/settings.
func (h *DogsAdminSettingsGetHandler) Process(
	ctx context.Context,
	_ api.DogsAdminSettingsGetRequestObject,
) (api.DogsAdminSettingsGetResponseObject, error) {
	enabled, err := h.settingsService.GetFlag(ctx, entities.FlagDogsBooking)
	if err != nil {
		return nil, err
	}

	return api.DogsAdminSettingsGet200JSONResponse{
		Success: true,
		Data:    api.AdminSettings{Flags: api.Flags{DogsBooking: enabled}},
	}, nil
}
