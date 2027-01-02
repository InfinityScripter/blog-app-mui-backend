package posts

import (
	"context"
	"strings"
	"unicode"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	commentsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/comments"
	postsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/posts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

const (
	targetTypePost    = "post"
	targetTypeComment = "comment"
	// maxNumber is the biggest whole number of JavaScript. It keeps offsets far from an overflow.
	maxNumber = 1<<53 - 1
)

const (
	messageEdited         = "Пост успешно обновлен"
	messagePublishChanged = "Статус публикации обновлён"
)

// trim removes spaces around a text. U+FEFF is a space for browsers, strings.TrimSpace keeps it.
func trim(text string) string {
	return strings.TrimFunc(text, func(symbol rune) bool { return unicode.IsSpace(symbol) || symbol == '\uFEFF' })
}

// editPost serves PATCH and PUT: both change only the given fields.
func editPost(
	ctx context.Context,
	postsService postsservice.Service,
	auditService auditservice.Service,
	id string,
	body api.EditPostRequest,
) (entities.Post, error) {
	patch, err := newPatch(body)
	if err != nil {
		return entities.Post{}, err
	}

	post, err := postsService.UpdatePost(ctx, requestctx.Actor(ctx).ID, id, patch)
	if err != nil {
		return entities.Post{}, err
	}

	auditService.Record(ctx, entities.AuditEvent{
		Action:     "post.updated",
		TargetType: targetTypePost,
		TargetID:   post.ID,
		Metadata:   map[string]any{"publish": post.Publish, "updatedFieldNames": fieldNames(body)},
	})

	return post, nil
}

// setPublish serves POST, PATCH and PUT: clients use all of them.
func setPublish(
	ctx context.Context,
	postsService postsservice.Service,
	auditService auditservice.Service,
	id string,
	status api.PublishStatus,
) (entities.Post, error) {
	post, err := postsService.SetPublish(ctx, requestctx.Actor(ctx).ID, id, entities.PublishStatus(status))
	if err != nil {
		return entities.Post{}, err
	}

	auditService.Record(ctx, entities.AuditEvent{
		Action:     "post.publish_changed",
		TargetType: targetTypePost,
		TargetID:   post.ID,
		Metadata:   map[string]any{"publish": post.Publish},
	})

	return post, nil
}

// newTarget ignores the parent when the client does not say that it is an answer.
func newTarget(id string, isReply bool, parentID *string) commentsservice.Target {
	target := commentsservice.Target{ID: id}
	if isReply {
		target.ParentID = utils.Value(parentID)
	}

	return target
}

func newCommentEvent(action, targetID, postID string, isReply bool) entities.AuditEvent {
	return entities.AuditEvent{
		Action:     action,
		TargetType: targetTypeComment,
		TargetID:   targetID,
		Metadata:   map[string]any{"postId": postID, "isReply": isReply},
	}
}
