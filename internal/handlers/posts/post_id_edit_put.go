package posts

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	postsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/posts"
)

// PostIDEditPutHandler changes an own post.
type PostIDEditPutHandler struct {
	postsService postsservice.Service
	auditService auditservice.Service
}

// NewPostIDEditPutHandler creates the handler.
func NewPostIDEditPutHandler(postsService postsservice.Service, auditService auditservice.Service) *PostIDEditPutHandler {
	return &PostIDEditPutHandler{postsService: postsService, auditService: auditService}
}

// Process handles PUT /api/post/{id}/edit.
func (h *PostIDEditPutHandler) Process(
	ctx context.Context,
	request api.PostIdEditPutRequestObject,
) (api.PostIdEditPutResponseObject, error) {
	post, err := editPost(ctx, h.postsService, h.auditService, request.Id, *request.Body)
	if err != nil {
		return nil, err
	}

	return api.PostIdEditPut200JSONResponse{Success: true, Message: messageEdited, Post: newPost(post)}, nil
}
