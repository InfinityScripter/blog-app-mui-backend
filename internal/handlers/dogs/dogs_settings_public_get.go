package dogs

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	settingsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/settings"
)

// DogsSettingsPublicGetHandler tells whether the booking form is open.
type DogsSettingsPublicGetHandler struct {
	settingsService settingsservice.Service
}

// NewDogsSettingsPublicGetHandler creates the handler.
func NewDogsSettingsPublicGetHandler(settingsService settingsservice.Service) *DogsSettingsPublicGetHandler {
	return &DogsSettingsPublicGetHandler{settingsService: settingsService}
}

// Process handles GET /api/dogs/settings/public.
func (h *DogsSettingsPublicGetHandler) Process(
	ctx context.Context,
	_ api.DogsSettingsPublicGetRequestObject,
) (api.DogsSettingsPublicGetResponseObject, error) {
	enabled, err := h.settingsService.GetFlag(ctx, entities.FlagDogsBooking)
	if err != nil {
		return nil, err
	}

	return api.DogsSettingsPublicGet200JSONResponse{Success: true, Data: api.Flags{DogsBooking: enabled}}, nil
}
