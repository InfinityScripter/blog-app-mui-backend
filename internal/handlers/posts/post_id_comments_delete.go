package posts

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	commentsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/comments"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// PostIDCommentsDeleteHandler deletes an own comment.
type PostIDCommentsDeleteHandler struct {
	commentsService commentsservice.Service
	auditService    auditservice.Service
}

// NewPostIDCommentsDeleteHandler creates the handler.
func NewPostIDCommentsDeleteHandler(
	commentsService commentsservice.Service,
	auditService auditservice.Service,
) *PostIDCommentsDeleteHandler {
	return &PostIDCommentsDeleteHandler{commentsService: commentsService, auditService: auditService}
}

// Process handles DELETE /api/post/{id}/comments.
func (h *PostIDCommentsDeleteHandler) Process(
	ctx context.Context,
	request api.PostIdCommentsDeleteRequestObject,
) (api.PostIdCommentsDeleteResponseObject, error) {
	isReply := utils.Value(request.Body.IsReply)
	target := newTarget(request.Body.CommentId, isReply, request.Body.ParentCommentId)

	post, err := h.commentsService.DeleteComment(ctx, requestctx.Actor(ctx).ID, request.Id, target)
	if err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, newCommentEvent("comment.deleted", request.Body.CommentId, request.Id, isReply))

	return api.PostIdCommentsDelete200JSONResponse{Message: "Comment deleted successfully", Post: newPost(post)}, nil
}
