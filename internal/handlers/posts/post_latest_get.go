package posts

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
	postsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/posts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// PostLatestGetHandler shows what else to read.
type PostLatestGetHandler struct {
	postsService postsservice.Service
}

// NewPostLatestGetHandler creates the handler.
func NewPostLatestGetHandler(postsService postsservice.Service) *PostLatestGetHandler {
	return &PostLatestGetHandler{postsService: postsService}
}

// Process handles GET /api/post/latest.
func (h *PostLatestGetHandler) Process(
	ctx context.Context,
	request api.PostLatestGetRequestObject,
) (api.PostLatestGetResponseObject, error) {
	title := trim(request.Params.Title)
	if title == "" {
		return nil, apperr.BadRequest(`Query parameter "title" is required.`)
	}

	found, err := h.postsService.GetLatestPosts(ctx, title, entities.ParseLang(utils.Value(request.Params.Lang)))
	if err != nil {
		return nil, err
	}

	posts := make([]api.Post, 0, len(found))
	for _, post := range found {
		posts = append(posts, newPost(post))
	}

	return api.PostLatestGet200JSONResponse{LatestPosts: posts}, nil
}
