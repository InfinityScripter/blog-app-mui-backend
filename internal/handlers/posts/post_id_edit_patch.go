package posts

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	postsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/posts"
)

// PostIDEditPatchHandler changes an own post.
type PostIDEditPatchHandler struct {
	postsService postsservice.Service
	auditService auditservice.Service
}

// NewPostIDEditPatchHandler creates the handler.
func NewPostIDEditPatchHandler(postsService postsservice.Service, auditService auditservice.Service) *PostIDEditPatchHandler {
	return &PostIDEditPatchHandler{postsService: postsService, auditService: auditService}
}

// Process handles PATCH /api/post/{id}/edit.
func (h *PostIDEditPatchHandler) Process(
	ctx context.Context,
	request api.PostIdEditPatchRequestObject,
) (api.PostIdEditPatchResponseObject, error) {
	post, err := editPost(ctx, h.postsService, h.auditService, request.Id, *request.Body)
	if err != nil {
		return nil, err
	}

	return api.PostIdEditPatch200JSONResponse{Success: true, Message: messageEdited, Post: newPost(post)}, nil
}
