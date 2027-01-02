package posts

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	postsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/posts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// PostSearchGetHandler finds posts by a text.
type PostSearchGetHandler struct {
	postsService postsservice.Service
}

// NewPostSearchGetHandler creates the handler.
func NewPostSearchGetHandler(postsService postsservice.Service) *PostSearchGetHandler {
	return &PostSearchGetHandler{postsService: postsService}
}

// Process handles GET /api/post/search.
func (h *PostSearchGetHandler) Process(
	ctx context.Context,
	request api.PostSearchGetRequestObject,
) (api.PostSearchGetResponseObject, error) {
	dashboard := utils.Value(request.Params.Dashboard)
	if request.Params.Dashboard != nil && dashboard != "true" && dashboard != "false" {
		return nil, apperr.BadRequest(`dashboard: must be "true" or "false"`)
	}

	found, err := h.postsService.SearchPosts(ctx, postsservice.SearchRequest{
		Viewer:  requestctx.Actor(ctx),
		Text:    utils.Value(request.Params.Query),
		OnlyOwn: dashboard == "true",
		Lang:    entities.ParseLang(utils.Value(request.Params.Lang)),
	})
	if err != nil {
		return nil, err
	}

	results := make([]api.Post, 0, len(found))
	for _, post := range found {
		results = append(results, newPostWithoutContent(post))
	}

	return api.PostSearchGet200JSONResponse{Results: results}, nil
}
