package bot

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/bot"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/botcontrol"
)

// AdminBotMockPostHandler switches the fake model of the bot.
type AdminBotMockPostHandler struct {
	botService   botcontrol.Service
	auditService auditservice.Service
}

// NewAdminBotMockPostHandler creates the handler.
func NewAdminBotMockPostHandler(botService botcontrol.Service, auditService auditservice.Service) *AdminBotMockPostHandler {
	return &AdminBotMockPostHandler{botService: botService, auditService: auditService}
}

// Process handles POST /api/admin/bot/mock.
func (h *AdminBotMockPostHandler) Process(
	ctx context.Context,
	request api.AdminBotMockPostRequestObject,
) (api.AdminBotMockPostResponseObject, error) {
	enabled := request.Body.Enabled

	isMockEnabled, err := h.botService.SetMock(ctx, enabled)
	if err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     "bot.mock_toggled",
		TargetType: targetTypeBot,
		Metadata:   map[string]any{"enabled": enabled},
	})

	message := "Mock выключен"
	if enabled {
		message = "Mock включён"
	}

	return api.AdminBotMockPost200JSONResponse{
		Success: true,
		Message: message,
		Data:    api.BotMockResult{IsMockEnabled: isMockEnabled},
	}, nil
}
