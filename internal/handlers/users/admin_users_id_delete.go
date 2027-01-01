package users

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/users"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	usersservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/users"
)

// AdminUsersIDDeleteHandler deletes an account.
type AdminUsersIDDeleteHandler struct {
	usersService usersservice.Service
	auditService auditservice.Service
}

// NewAdminUsersIDDeleteHandler creates the handler.
func NewAdminUsersIDDeleteHandler(usersService usersservice.Service, auditService auditservice.Service) *AdminUsersIDDeleteHandler {
	return &AdminUsersIDDeleteHandler{usersService: usersService, auditService: auditService}
}

// Process handles DELETE /api/admin/users/{id}.
func (h *AdminUsersIDDeleteHandler) Process(
	ctx context.Context,
	request api.AdminUsersIdDeleteRequestObject,
) (api.AdminUsersIdDeleteResponseObject, error) {
	adminID := requestctx.Actor(ctx).ID

	if err := h.usersService.DeleteUser(ctx, adminID, request.Id); err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     "user.deleted",
		TargetType: "user",
		TargetID:   request.Id,
		Metadata:   map[string]any{"deletedByAdminId": adminID},
	})

	return api.AdminUsersIdDelete200JSONResponse{Success: true, Message: "User deleted"}, nil
}
