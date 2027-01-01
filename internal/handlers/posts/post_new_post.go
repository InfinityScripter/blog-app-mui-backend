package posts

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	postsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/posts"
)

// PostNewPostHandler creates a post.
type PostNewPostHandler struct {
	postsService postsservice.Service
	auditService auditservice.Service
}

// NewPostNewPostHandler creates the handler.
func NewPostNewPostHandler(postsService postsservice.Service, auditService auditservice.Service) *PostNewPostHandler {
	return &PostNewPostHandler{postsService: postsService, auditService: auditService}
}

// Process handles POST /api/post/new.
func (h *PostNewPostHandler) Process(ctx context.Context, request api.PostNewPostRequestObject) (api.PostNewPostResponseObject, error) {
	fields, err := newPatch(api.EditPostRequest(*request.Body))
	if err != nil {
		return nil, err
	}

	post, err := h.postsService.CreatePost(ctx, requestctx.Actor(ctx).ID, fields)
	if err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     "post.created",
		TargetType: targetTypePost,
		TargetID:   post.ID,
		Metadata:   map[string]any{"publish": post.Publish, "tagCount": len(post.Tags), "hasCover": post.CoverURL != ""},
	})

	return api.PostNewPost201JSONResponse{Success: true, Message: "Пост успешно создан", Post: newPost(post)}, nil
}
