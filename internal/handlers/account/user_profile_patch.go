// Package account answers requests of a signed-in user about the own account.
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

const targetTypeUser = "user"

// UserProfilePatchHandler changes the name.
type UserProfilePatchHandler struct {
	accountService accountservice.Service
	auditService   auditservice.Service
}

// NewUserProfilePatchHandler creates the handler.
func NewUserProfilePatchHandler(
	accountService accountservice.Service,
	auditService auditservice.Service,
) *UserProfilePatchHandler {
	return &UserProfilePatchHandler{accountService: accountService, auditService: auditService}
}

// Process handles PATCH /api/user/profile.
func (h *UserProfilePatchHandler) Process(
	ctx context.Context,
	request api.UserProfilePatchRequestObject,
) (api.UserProfilePatchResponseObject, error) {
	user, err := h.accountService.SetName(ctx, requestctx.Actor(ctx).ID, strings.TrimSpace(request.Body.Name))
	if err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     "user.profile.updated",
		TargetType: targetTypeUser,
		TargetID:   user.ID,
		Metadata:   map[string]any{"fields": []string{"name"}},
	})

	return api.UserProfilePatch200JSONResponse{
		Success: true,
		Message: "Profile updated successfully",
		User:    converters.PublicUser(user),
	}, nil
}
