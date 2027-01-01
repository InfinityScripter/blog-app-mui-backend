// Package bot answers requests of the admin page that controls the news bot.
package bot

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/bot"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/botcontrol"
)

// targetTypeBot is the target of audit events in this package.
const targetTypeBot = "bot"

// AdminBotStatusGetHandler shows what the bot uses now.
type AdminBotStatusGetHandler struct {
	botService botcontrol.Service
}

// NewAdminBotStatusGetHandler creates the handler.
func NewAdminBotStatusGetHandler(botService botcontrol.Service) *AdminBotStatusGetHandler {
	return &AdminBotStatusGetHandler{botService: botService}
}

// Process handles GET /api/admin/bot/status.
func (h *AdminBotStatusGetHandler) Process(
	ctx context.Context,
	_ api.AdminBotStatusGetRequestObject,
) (api.AdminBotStatusGetResponseObject, error) {
	status, err := h.botService.GetStatus(ctx)
	if err != nil {
		return nil, err
	}

	return api.AdminBotStatusGet200JSONResponse{Success: true, Data: api.BotStatus(status)}, nil
}
