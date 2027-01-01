package account

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/converters"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/account"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	accountservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/account"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
)

// UserAvatarDeleteHandler removes the avatar.
type UserAvatarDeleteHandler struct {
	accountService accountservice.Service
	auditService   auditservice.Service
}

// NewUserAvatarDeleteHandler creates the handler.
func NewUserAvatarDeleteHandler(
	accountService accountservice.Service,
	auditService auditservice.Service,
) *UserAvatarDeleteHandler {
	return &UserAvatarDeleteHandler{accountService: accountService, auditService: auditService}
}

// Process handles DELETE /api/user/avatar.
func (h *UserAvatarDeleteHandler) Process(
	ctx context.Context,
	_ api.UserAvatarDeleteRequestObject,
) (api.UserAvatarDeleteResponseObject, error) {
	user, err := h.accountService.SetAvatar(ctx, requestctx.Actor(ctx).ID, nil)
	if err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     "user.avatar.removed",
		TargetType: targetTypeUser,
		TargetID:   user.ID,
	})

	return api.UserAvatarDelete200JSONResponse{
		Success: true,
		Message: "Avatar removed successfully",
		User:    converters.PublicUser(user),
	}, nil
}
