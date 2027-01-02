package posts

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	postsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/posts"
)

// PostIDPublishPatchHandler publishes an own post or hides it.
type PostIDPublishPatchHandler struct {
	postsService postsservice.Service
	auditService auditservice.Service
}

// NewPostIDPublishPatchHandler creates the handler.
func NewPostIDPublishPatchHandler(postsService postsservice.Service, auditService auditservice.Service) *PostIDPublishPatchHandler {
	return &PostIDPublishPatchHandler{postsService: postsService, auditService: auditService}
}

// Process handles PATCH /api/post/{id}/publish.
func (h *PostIDPublishPatchHandler) Process(
	ctx context.Context,
	request api.PostIdPublishPatchRequestObject,
) (api.PostIdPublishPatchResponseObject, error) {
	post, err := setPublish(ctx, h.postsService, h.auditService, request.Id, request.Body.Publish)
	if err != nil {
		return nil, err
	}

	return api.PostIdPublishPatch200JSONResponse{Message: messagePublishChanged, Post: newPost(post)}, nil
}
