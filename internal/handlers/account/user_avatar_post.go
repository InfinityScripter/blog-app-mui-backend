package account

import (
	"context"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/converters"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/account"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	accountservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/account"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
)

// UserAvatarPostHandler sets the avatar.
type UserAvatarPostHandler struct {
	accountService accountservice.Service
	auditService   auditservice.Service
}

// NewUserAvatarPostHandler creates the handler.
func NewUserAvatarPostHandler(
	accountService accountservice.Service,
	auditService auditservice.Service,
) *UserAvatarPostHandler {
	return &UserAvatarPostHandler{accountService: accountService, auditService: auditService}
}

// Process handles POST /api/user/avatar.
func (h *UserAvatarPostHandler) Process(
	ctx context.Context,
	request api.UserAvatarPostRequestObject,
) (api.UserAvatarPostResponseObject, error) {
	avatarURL := strings.TrimSpace(request.Body.AvatarURL)

	user, err := h.accountService.SetAvatar(ctx, requestctx.Actor(ctx).ID, &avatarURL)
	if err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     "user.avatar.updated",
		TargetType: targetTypeUser,
		TargetID:   user.ID,
	})

	return api.UserAvatarPost200JSONResponse{
		Success: true,
		Message: "Avatar updated successfully",
		User:    converters.PublicUser(user),
	}, nil
}
