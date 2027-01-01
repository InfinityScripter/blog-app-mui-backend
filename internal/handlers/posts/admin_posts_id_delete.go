package posts

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
	postsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/posts"
)

// AdminPostsIDDeleteHandler deletes any post.
type AdminPostsIDDeleteHandler struct {
	postsService postsservice.Service
}

// NewAdminPostsIDDeleteHandler creates the handler.
func NewAdminPostsIDDeleteHandler(postsService postsservice.Service) *AdminPostsIDDeleteHandler {
	return &AdminPostsIDDeleteHandler{postsService: postsService}
}

// Process handles DELETE /api/admin/posts/{id}.
func (h *AdminPostsIDDeleteHandler) Process(
	ctx context.Context,
	request api.AdminPostsIdDeleteRequestObject,
) (api.AdminPostsIdDeleteResponseObject, error) {
	if err := h.postsService.DeleteAnyPost(ctx, request.Id); err != nil {
		return nil, err
	}

	return api.AdminPostsIdDelete200JSONResponse{Success: true, Message: "Post deleted"}, nil
}
