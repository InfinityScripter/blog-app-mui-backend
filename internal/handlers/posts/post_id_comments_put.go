package posts

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	commentsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/comments"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// PostIDCommentsPutHandler changes an own comment.
type PostIDCommentsPutHandler struct {
	commentsService commentsservice.Service
	auditService    auditservice.Service
}

// NewPostIDCommentsPutHandler creates the handler.
func NewPostIDCommentsPutHandler(commentsService commentsservice.Service, auditService auditservice.Service) *PostIDCommentsPutHandler {
	return &PostIDCommentsPutHandler{commentsService: commentsService, auditService: auditService}
}

// Process handles PUT /api/post/{id}/comments.
func (h *PostIDCommentsPutHandler) Process(
	ctx context.Context,
	request api.PostIdCommentsPutRequestObject,
) (api.PostIdCommentsPutResponseObject, error) {
	isReply := utils.Value(request.Body.IsReply)
	target := newTarget(request.Body.CommentId, isReply, request.Body.ParentCommentId)

	post, err := h.commentsService.EditComment(
		ctx,
		requestctx.Actor(ctx).ID,
		request.Id,
		target,
		trim(request.Body.Message),
	)
	if err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, newCommentEvent("comment.updated", request.Body.CommentId, request.Id, isReply))

	return api.PostIdCommentsPut200JSONResponse{Message: "Comment updated successfully", Post: newPost(post)}, nil
}
