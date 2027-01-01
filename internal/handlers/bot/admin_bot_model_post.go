package bot

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/bot"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/botcontrol"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// AdminBotModelPostHandler switches the bot to another model.
type AdminBotModelPostHandler struct {
	botService   botcontrol.Service
	auditService auditservice.Service
}

// NewAdminBotModelPostHandler creates the handler.
func NewAdminBotModelPostHandler(botService botcontrol.Service, auditService auditservice.Service) *AdminBotModelPostHandler {
	return &AdminBotModelPostHandler{botService: botService, auditService: auditService}
}

// Process handles POST /api/admin/bot/model.
func (h *AdminBotModelPostHandler) Process(
	ctx context.Context,
	request api.AdminBotModelPostRequestObject,
) (api.AdminBotModelPostResponseObject, error) {
	provider, model := utils.Value(request.Body.Provider), utils.Value(request.Body.Model)
	if provider == "" || model == "" {
		return nil, apperr.BadRequest("provider and model are required")
	}

	validation, err := h.botService.SetModel(ctx, provider, model)
	if err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     "bot.model_changed",
		TargetType: targetTypeBot,
		Metadata:   map[string]any{"provider": provider, "model": model},
	})

	return api.AdminBotModelPost200JSONResponse{
		Success: true,
		Message: "Модель обновлена",
		Data:    api.BotModelResult{Validation: validation},
	}, nil
}
