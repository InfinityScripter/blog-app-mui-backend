package bot

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/bot"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/botcontrol"
)

// AdminBotProvidersGetHandler lists providers of language models.
type AdminBotProvidersGetHandler struct {
	botService botcontrol.Service
}

// NewAdminBotProvidersGetHandler creates the handler.
func NewAdminBotProvidersGetHandler(botService botcontrol.Service) *AdminBotProvidersGetHandler {
	return &AdminBotProvidersGetHandler{botService: botService}
}

// Process handles GET /api/admin/bot/providers.
func (h *AdminBotProvidersGetHandler) Process(
	ctx context.Context,
	_ api.AdminBotProvidersGetRequestObject,
) (api.AdminBotProvidersGetResponseObject, error) {
	list, err := h.botService.GetProviders(ctx)
	if err != nil {
		return nil, err
	}

	providers := make([]api.BotProvider, 0, len(list))
	for _, provider := range list {
		providers = append(providers, api.BotProvider(provider))
	}

	return api.AdminBotProvidersGet200JSONResponse{Success: true, Data: api.BotProviders{Providers: providers}}, nil
}
