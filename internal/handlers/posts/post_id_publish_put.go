package posts

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	postsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/posts"
)

// PostIDPublishPutHandler publishes an own post or hides it.
type PostIDPublishPutHandler struct {
	postsService postsservice.Service
	auditService auditservice.Service
}

// NewPostIDPublishPutHandler creates the handler.
func NewPostIDPublishPutHandler(postsService postsservice.Service, auditService auditservice.Service) *PostIDPublishPutHandler {
	return &PostIDPublishPutHandler{postsService: postsService, auditService: auditService}
}

// Process handles PUT /api/post/{id}/publish.
func (h *PostIDPublishPutHandler) Process(
	ctx context.Context,
	request api.PostIdPublishPutRequestObject,
) (api.PostIdPublishPutResponseObject, error) {
	post, err := setPublish(ctx, h.postsService, h.auditService, request.Id, request.Body.Publish)
	if err != nil {
		return nil, err
	}

	return api.PostIdPublishPut200JSONResponse{Message: messagePublishChanged, Post: newPost(post)}, nil
}
