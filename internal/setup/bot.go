package setup

import (
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/bot"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/handlers/bot"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/botcontrol"
)

func (c *container) registerBot() error {
	botService := botcontrol.New(c.config.Clients.BotControl, c.logger)

	return c.mount(api.Handlers{
		AdminBotStatusGetHandler:       bot.NewAdminBotStatusGetHandler(botService),
		AdminBotProvidersGetHandler:    bot.NewAdminBotProvidersGetHandler(botService),
		AdminBotModelsGetHandler:       bot.NewAdminBotModelsGetHandler(botService),
		AdminBotModelsHealthGetHandler: bot.NewAdminBotModelsHealthGetHandler(botService),
		AdminBotModelPostHandler:       bot.NewAdminBotModelPostHandler(botService, c.auditService),
		AdminBotMockPostHandler:        bot.NewAdminBotMockPostHandler(botService, c.auditService),
	})
}
