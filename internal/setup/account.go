package setup

import (
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/account"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/handlers/account"
	accountservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/account"
)

func (c *container) registerAccount() error {
	accountService := accountservice.New(c.usersRepository)

	return c.mount(api.Handlers{
		UserProfilePatchHandler:       account.NewUserProfilePatchHandler(accountService, c.auditService),
		UserAvatarPostHandler:         account.NewUserAvatarPostHandler(accountService, c.auditService),
		UserAvatarDeleteHandler:       account.NewUserAvatarDeleteHandler(accountService, c.auditService),
		UserChangePasswordPostHandler: account.NewUserChangePasswordPostHandler(accountService, c.auditService),
	})
}
