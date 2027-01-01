// Package settings answers requests about feature flags.
package settings

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/settings"
	settingsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/settings"
)

// SettingsPublicGetHandler shows the flags that the public site needs.
type SettingsPublicGetHandler struct {
	settingsService settingsservice.Service
}

// NewSettingsPublicGetHandler creates the handler.
func NewSettingsPublicGetHandler(settingsService settingsservice.Service) *SettingsPublicGetHandler {
	return &SettingsPublicGetHandler{settingsService: settingsService}
}

// Process handles GET /api/settings/public.
func (h *SettingsPublicGetHandler) Process(
	ctx context.Context,
	_ api.SettingsPublicGetRequestObject,
) (api.SettingsPublicGetResponseObject, error) {
	enabled, err := h.settingsService.GetFlag(ctx, entities.FlagPdCollection)
	if err != nil {
		return nil, err
	}

	return api.SettingsPublicGet200JSONResponse{
		Success: true,
		Data:    api.PublicSettings{PdCollection: enabled},
	}, nil
}
