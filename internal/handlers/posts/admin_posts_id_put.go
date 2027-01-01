package posts

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
	postsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/posts"
)

// AdminPostsIDPutHandler changes any post.
type AdminPostsIDPutHandler struct {
	postsService postsservice.Service
}

// NewAdminPostsIDPutHandler creates the handler.
func NewAdminPostsIDPutHandler(postsService postsservice.Service) *AdminPostsIDPutHandler {
	return &AdminPostsIDPutHandler{postsService: postsService}
}

// Process handles PUT /api/admin/posts/{id}.
func (h *AdminPostsIDPutHandler) Process(
	ctx context.Context,
	request api.AdminPostsIdPutRequestObject,
) (api.AdminPostsIdPutResponseObject, error) {
	patch, err := newPatch(*request.Body)
	if err != nil {
		return nil, err
	}

	post, err := h.postsService.UpdateAnyPost(ctx, request.Id, patch)
	if err != nil {
		return nil, err
	}

	return api.AdminPostsIdPut200JSONResponse{Post: newPost(post)}, nil
}
