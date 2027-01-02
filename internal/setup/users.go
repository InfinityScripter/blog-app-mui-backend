package setup

import (
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/users"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/handlers/users"
	usersservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/users"
)

func (c *container) registerUsers() error {
	usersService := usersservice.New(c.usersRepository)

	return c.mount(api.Handlers{
		AdminUsersGetHandler:      users.NewAdminUsersGetHandler(usersService),
		AdminUsersIdDeleteHandler: users.NewAdminUsersIDDeleteHandler(usersService, c.auditService),
	})
}
