package posts

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	commentsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/comments"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// PostIDCommentsPostHandler adds a comment or an answer.
type PostIDCommentsPostHandler struct {
	commentsService commentsservice.Service
	auditService    auditservice.Service
}

// NewPostIDCommentsPostHandler creates the handler.
func NewPostIDCommentsPostHandler(commentsService commentsservice.Service, auditService auditservice.Service) *PostIDCommentsPostHandler {
	return &PostIDCommentsPostHandler{commentsService: commentsService, auditService: auditService}
}

// Process handles POST /api/post/{id}/comments.
func (h *PostIDCommentsPostHandler) Process(
	ctx context.Context,
	request api.PostIdCommentsPostRequestObject,
) (api.PostIdCommentsPostResponseObject, error) {
	parentID := utils.Value(request.Body.ParentCommentId)

	post, err := h.commentsService.AddComment(ctx, requestctx.Actor(ctx).ID, request.Id, commentsservice.NewComment{
		Message:  trim(request.Body.Message),
		ParentID: parentID,
		TagUser:  utils.Value(request.Body.TagUser),
	})
	if err != nil {
		return nil, err
	}

	// The target is the post: the new comment has no address of its own in this event.
	h.auditService.Record(ctx, newCommentEvent("comment.created", request.Id, request.Id, parentID != ""))

	return api.PostIdCommentsPost200JSONResponse{Message: "Comment added successfully", Post: newPost(post)}, nil
}
