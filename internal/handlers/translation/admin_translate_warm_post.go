// Package translation answers requests about translations of posts.
package translation

import (
	"context"
	"fmt"
	"slices"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/translation"
	translationservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/translation"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// AdminTranslateWarmPostHandler starts the translation of all published posts.
type AdminTranslateWarmPostHandler struct {
	translationService translationservice.Service
}

// NewAdminTranslateWarmPostHandler creates the handler.
func NewAdminTranslateWarmPostHandler(translationService translationservice.Service) *AdminTranslateWarmPostHandler {
	return &AdminTranslateWarmPostHandler{translationService: translationService}
}

// Process handles POST /api/admin/translate/warm.
func (h *AdminTranslateWarmPostHandler) Process(
	ctx context.Context,
	request api.AdminTranslateWarmPostRequestObject,
) (api.AdminTranslateWarmPostResponseObject, error) {
	langs := entities.TranslatedLangs()

	if request.Params.Lang != nil {
		lang := entities.Lang(*request.Params.Lang)
		if !slices.Contains(langs, lang) {
			return nil, apperr.BadRequest(fmt.Sprintf(
				"Unsupported lang '%s'. '%s' is the original (never translated).", lang, entities.LangRU,
			))
		}

		langs = []entities.Lang{lang}
	}

	scope := entities.TranslationSummary
	if utils.Value(request.Params.Mode) == string(entities.TranslationFull) {
		scope = entities.TranslationFull
	}

	mode := api.WarmMode(scope)

	if !h.translationService.WarmAll(ctx, langs, scope) {
		return api.AdminTranslateWarmPost200JSONResponse{
			Success: true,
			Message: "A translation warmup is already running.",
			Data:    api.WarmState{Started: false, Running: true, Mode: mode},
		}, nil
	}

	return api.AdminTranslateWarmPost202JSONResponse{
		Success: true,
		Message: fmt.Sprintf("Translation warmup started (mode=%s). Runs in the background.", mode),
		Data:    api.WarmState{Started: true, Running: true, Mode: mode},
	}, nil
}
