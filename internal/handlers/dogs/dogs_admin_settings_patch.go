package dogs

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	settingsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/settings"
)

// DogsAdminSettingsPatchHandler opens or closes the booking form.
type DogsAdminSettingsPatchHandler struct {
	settingsService settingsservice.Service
	auditService    auditservice.Service
}

// NewDogsAdminSettingsPatchHandler creates the handler.
func NewDogsAdminSettingsPatchHandler(
	settingsService settingsservice.Service,
	auditService auditservice.Service,
) *DogsAdminSettingsPatchHandler {
	return &DogsAdminSettingsPatchHandler{settingsService: settingsService, auditService: auditService}
}

// Process handles PATCH /api/dogs/admin/settings.
func (h *DogsAdminSettingsPatchHandler) Process(
	ctx context.Context,
	request api.DogsAdminSettingsPatchRequestObject,
) (api.DogsAdminSettingsPatchResponseObject, error) {
	enabled := request.Body.Enabled

	if err := h.settingsService.SetFlag(ctx, entities.FlagDogsBooking, enabled); err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     "dogs.settings.booking_toggled",
		TargetType: "setting",
		TargetID:   string(entities.FlagDogsBooking),
		Metadata:   map[string]any{"enabled": enabled},
	})

	message := "Онлайн-запись выключена"
	if enabled {
		message = "Онлайн-запись включена"
	}

	return api.DogsAdminSettingsPatch200JSONResponse{
		Success: true,
		Message: message,
		Data:    api.Flags{DogsBooking: enabled},
	}, nil
}
