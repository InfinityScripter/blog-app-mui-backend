// Package users answers requests of an admin about accounts.
package users

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/users"
	usersservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/users"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

// AdminUsersGetHandler lists all accounts.
type AdminUsersGetHandler struct {
	usersService usersservice.Service
}

// NewAdminUsersGetHandler creates the handler.
func NewAdminUsersGetHandler(usersService usersservice.Service) *AdminUsersGetHandler {
	return &AdminUsersGetHandler{usersService: usersService}
}

// Process handles GET /api/admin/users.
func (h *AdminUsersGetHandler) Process(
	ctx context.Context,
	_ api.AdminUsersGetRequestObject,
) (api.AdminUsersGetResponseObject, error) {
	users, err := h.usersService.GetUsers(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]api.AdminUser, 0, len(users))

	for _, user := range users {
		list = append(list, api.AdminUser{
			Id:              user.ID,
			Name:            user.Name,
			Email:           user.Email,
			AvatarURL:       user.AvatarURL,
			Role:            string(user.Role),
			IsEmailVerified: user.IsEmailVerified,
			IsLocked:        user.IsLocked,
			CreatedAt:       timestamp.New(user.CreatedAt),
		})
	}

	return api.AdminUsersGet200JSONResponse{Users: list}, nil
}
