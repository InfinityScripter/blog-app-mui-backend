package bot

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/bot"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/botcontrol"
)

// AdminBotModelsHealthGetHandler shows which models answer.
type AdminBotModelsHealthGetHandler struct {
	botService botcontrol.Service
}

// NewAdminBotModelsHealthGetHandler creates the handler.
func NewAdminBotModelsHealthGetHandler(botService botcontrol.Service) *AdminBotModelsHealthGetHandler {
	return &AdminBotModelsHealthGetHandler{botService: botService}
}

// Process handles GET /api/admin/bot/models-health.
func (h *AdminBotModelsHealthGetHandler) Process(
	ctx context.Context,
	_ api.AdminBotModelsHealthGetRequestObject,
) (api.AdminBotModelsHealthGetResponseObject, error) {
	health, err := h.botService.GetModelsHealth(ctx)
	if err != nil {
		return nil, err
	}

	checks := make([]api.BotModelCheck, 0, len(health.Checks))
	for _, check := range health.Checks {
		checks = append(checks, api.BotModelCheck(check))
	}

	return api.AdminBotModelsHealthGet200JSONResponse{
		Success: true,
		Data:    api.BotModelsHealth{Healthy: health.Healthy, Checks: checks},
	}, nil
}
