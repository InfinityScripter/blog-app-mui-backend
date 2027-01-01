package settings

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/settings"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	settingsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/settings"
)

// AdminSettingsAutoPublishPostHandler switches one auto-publish flag of the news bot.
type AdminSettingsAutoPublishPostHandler struct {
	settingsService settingsservice.Service
	auditService    auditservice.Service
}

// NewAdminSettingsAutoPublishPostHandler creates the handler.
func NewAdminSettingsAutoPublishPostHandler(
	settingsService settingsservice.Service,
	auditService auditservice.Service,
) *AdminSettingsAutoPublishPostHandler {
	return &AdminSettingsAutoPublishPostHandler{settingsService: settingsService, auditService: auditService}
}

// Process handles POST /api/admin/settings/auto-publish. The spec lists the allowed keys,
// so this operation cannot change the collection of personal data.
func (h *AdminSettingsAutoPublishPostHandler) Process(
	ctx context.Context,
	request api.AdminSettingsAutoPublishPostRequestObject,
) (api.AdminSettingsAutoPublishPostResponseObject, error) {
	key, enabled := string(request.Body.Key), request.Body.Enabled

	if err := h.settingsService.SetFlag(ctx, entities.Flag(key), enabled); err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     "settings.auto_publish_toggled",
		TargetType: targetTypeSetting,
		TargetID:   key,
		Metadata:   map[string]any{"enabled": enabled},
	})

	message := "Автопубликация выключена"
	if enabled {
		message = "Автопубликация включена"
	}

	return api.AdminSettingsAutoPublishPost200JSONResponse{
		Success: true,
		Message: message,
		Data:    map[string]bool{key: enabled},
	}, nil
}
