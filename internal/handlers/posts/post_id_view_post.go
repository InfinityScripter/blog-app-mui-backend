package posts

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
	postsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/posts"
)

// PostIDViewPostHandler counts a reader.
type PostIDViewPostHandler struct {
	postsService postsservice.Service
}

// NewPostIDViewPostHandler creates the handler.
func NewPostIDViewPostHandler(postsService postsservice.Service) *PostIDViewPostHandler {
	return &PostIDViewPostHandler{postsService: postsService}
}

// Process handles POST /api/post/{id}/view. The audit trail has no views: there are too many of them.
func (h *PostIDViewPostHandler) Process(
	ctx context.Context,
	request api.PostIdViewPostRequestObject,
) (api.PostIdViewPostResponseObject, error) {
	views, err := h.postsService.AddView(ctx, request.Id)
	if err != nil {
		return nil, err
	}

	return api.PostIdViewPost200JSONResponse{Message: "View counted", TotalViews: views}, nil
}
