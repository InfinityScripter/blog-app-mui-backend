package posts

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	postsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/posts"
)

// PostIDPublishPostHandler publishes an own post or hides it.
type PostIDPublishPostHandler struct {
	postsService postsservice.Service
	auditService auditservice.Service
}

// NewPostIDPublishPostHandler creates the handler.
func NewPostIDPublishPostHandler(postsService postsservice.Service, auditService auditservice.Service) *PostIDPublishPostHandler {
	return &PostIDPublishPostHandler{postsService: postsService, auditService: auditService}
}

// Process handles POST /api/post/{id}/publish.
func (h *PostIDPublishPostHandler) Process(
	ctx context.Context,
	request api.PostIdPublishPostRequestObject,
) (api.PostIdPublishPostResponseObject, error) {
	post, err := setPublish(ctx, h.postsService, h.auditService, request.Id, request.Body.Publish)
	if err != nil {
		return nil, err
	}

	return api.PostIdPublishPost200JSONResponse{Message: messagePublishChanged, Post: newPost(post)}, nil
}
