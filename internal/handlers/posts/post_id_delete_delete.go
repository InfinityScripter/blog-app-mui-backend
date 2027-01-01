package posts

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	postsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/posts"
)

// PostIDDeleteDeleteHandler deletes an own post.
type PostIDDeleteDeleteHandler struct {
	postsService postsservice.Service
	auditService auditservice.Service
}

// NewPostIDDeleteDeleteHandler creates the handler.
func NewPostIDDeleteDeleteHandler(postsService postsservice.Service, auditService auditservice.Service) *PostIDDeleteDeleteHandler {
	return &PostIDDeleteDeleteHandler{postsService: postsService, auditService: auditService}
}

// Process handles DELETE /api/post/{id}/delete.
func (h *PostIDDeleteDeleteHandler) Process(
	ctx context.Context,
	request api.PostIdDeleteDeleteRequestObject,
) (api.PostIdDeleteDeleteResponseObject, error) {
	if err := h.postsService.DeletePost(ctx, requestctx.Actor(ctx).ID, request.Id); err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     "post.deleted",
		TargetType: targetTypePost,
		TargetID:   request.Id,
	})

	return api.PostIdDeleteDelete200JSONResponse{Success: true, Message: "Пост успешно удалён"}, nil
}
