package settings

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/settings"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	settingsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/settings"
)

const targetTypeSetting = "setting"

// AdminSettingsPdCollectionPostHandler switches the collection of personal data.
type AdminSettingsPdCollectionPostHandler struct {
	settingsService settingsservice.Service
	auditService    auditservice.Service
}

// NewAdminSettingsPdCollectionPostHandler creates the handler.
func NewAdminSettingsPdCollectionPostHandler(
	settingsService settingsservice.Service,
	auditService auditservice.Service,
) *AdminSettingsPdCollectionPostHandler {
	return &AdminSettingsPdCollectionPostHandler{settingsService: settingsService, auditService: auditService}
}

// Process handles POST /api/admin/settings/pd-collection.
func (h *AdminSettingsPdCollectionPostHandler) Process(
	ctx context.Context,
	request api.AdminSettingsPdCollectionPostRequestObject,
) (api.AdminSettingsPdCollectionPostResponseObject, error) {
	enabled := request.Body.Enabled

	if err := h.settingsService.SetFlag(ctx, entities.FlagPdCollection, enabled); err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     "settings.pd_collection_toggled",
		TargetType: targetTypeSetting,
		TargetID:   string(entities.FlagPdCollection),
		Metadata:   map[string]any{"enabled": enabled},
	})

	message := "Сбор персональных данных выключен"
	if enabled {
		message = "Сбор персональных данных включён"
	}

	return api.AdminSettingsPdCollectionPost200JSONResponse{
		Success: true,
		Message: message,
		Data:    map[string]bool{string(entities.FlagPdCollection): enabled},
	}, nil
}
