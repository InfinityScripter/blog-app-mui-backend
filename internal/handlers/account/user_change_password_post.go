package account

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/account"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	accountservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/account"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
)

// UserChangePasswordPostHandler changes the password.
type UserChangePasswordPostHandler struct {
	accountService accountservice.Service
	auditService   auditservice.Service
}

// NewUserChangePasswordPostHandler creates the handler.
func NewUserChangePasswordPostHandler(
	accountService accountservice.Service,
	auditService auditservice.Service,
) *UserChangePasswordPostHandler {
	return &UserChangePasswordPostHandler{accountService: accountService, auditService: auditService}
}

// Process handles POST /api/user/change-password.
func (h *UserChangePasswordPostHandler) Process(
	ctx context.Context,
	request api.UserChangePasswordPostRequestObject,
) (api.UserChangePasswordPostResponseObject, error) {
	userID := requestctx.Actor(ctx).ID

	err := h.accountService.ChangePassword(ctx, userID, request.Body.CurrentPassword, request.Body.NewPassword)
	if err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     "user.password.changed",
		TargetType: targetTypeUser,
		TargetID:   userID,
	})

	return api.UserChangePasswordPost200JSONResponse{Success: true, Message: "Password changed successfully"}, nil
}
