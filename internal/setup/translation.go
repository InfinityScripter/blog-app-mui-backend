package setup

import (
	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/translator"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/translation"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/handlers/translation"
	translationsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/translations"
	translationservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/translation"
)

func (a *App) newTranslationService() translationservice.Service {
	return translationservice.New(
		translationsrepo.New(a.blogDB),
		translator.New(a.config.Clients.OpenRouter, a.config.Clients.DeepL),
		a.logger,
	)
}

func (c *container) registerTranslation() error {
	return c.mount(api.Handlers{
		AdminTranslateWarmPostHandler: translation.NewAdminTranslateWarmPostHandler(c.translationService),
	})
}
