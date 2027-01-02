package bot

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/bot"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/botcontrol"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// AdminBotModelsGetHandler lists models of one provider.
type AdminBotModelsGetHandler struct {
	botService botcontrol.Service
}

// NewAdminBotModelsGetHandler creates the handler.
func NewAdminBotModelsGetHandler(botService botcontrol.Service) *AdminBotModelsGetHandler {
	return &AdminBotModelsGetHandler{botService: botService}
}

// Process handles GET /api/admin/bot/models.
func (h *AdminBotModelsGetHandler) Process(
	ctx context.Context,
	request api.AdminBotModelsGetRequestObject,
) (api.AdminBotModelsGetResponseObject, error) {
	provider := utils.Value(request.Params.Provider)
	if provider == "" {
		return nil, apperr.BadRequest("provider is required")
	}

	list, err := h.botService.GetModels(ctx, provider)
	if err != nil {
		return nil, err
	}

	models := make([]api.BotModel, 0, len(list))
	for _, model := range list {
		models = append(models, api.BotModel{Id: model.ID, Note: model.Note, Tier: api.BotModelTier(model.Tier)})
	}

	return api.AdminBotModelsGet200JSONResponse{Success: true, Data: api.BotModels{Provider: provider, Models: models}}, nil
}
