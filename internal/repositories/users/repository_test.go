package users_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres/postgrestest"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/users"
)

func TestAccounts(t *testing.T) {
	repository := users.New(postgrestest.New(t, postgrestest.Blog))
	ctx := t.Context()
	ann := entities.User{ID: "ann", Email: "ann@example.com", Role: entities.RoleUser, PasswordHash: new("hash")}

	require.NoError(t, repository.CreateUser(ctx, ann))

	t.Run("one address is one account", func(t *testing.T) {
		err := repository.CreateUser(ctx, entities.User{ID: "other", Email: "ANN@example.com", Role: entities.RoleUser})

		require.ErrorIs(t, err, repositories.ErrDuplicate)
	})

	t.Run("a change of a missing account", func(t *testing.T) {
		require.ErrorIs(t, repository.SetName(ctx, "nobody", "name"), repositories.ErrNotFound)
	})

	t.Run("failed logins lock the account", func(t *testing.T) {
		for attempt := range 3 {
			require.NoError(t, repository.AddFailedLogin(ctx, "ann", 3))

			user, err := repository.GetUserByID(ctx, "ann")
			require.NoError(t, err)
			require.Equal(t, attempt+1, user.FailedLoginAttempts)
			require.Equal(t, attempt == 2, user.IsLocked)
		}
	})

	t.Run("each provider has its own id and fills only empty fields", func(t *testing.T) {
		google := entities.OAuthProfile{Provider: entities.OAuthGoogle, ProviderUserID: "1", Name: "Ann", AvatarURL: new("/google.png")}
		yandex := entities.OAuthProfile{Provider: entities.OAuthYandex, ProviderUserID: "2", Name: "Anna", AvatarURL: new("/yandex.png")}

		require.NoError(t, repository.LinkOAuthAccount(ctx, "ann", google))
		require.NoError(t, repository.LinkOAuthAccount(ctx, "ann", yandex))

		user, err := repository.GetUserByProviderID(ctx, entities.OAuthYandex, "2")
		require.NoError(t, err)
		require.Equal(t, "1", *user.GoogleID)
		require.Equal(t, "Ann", user.Name)
		require.Equal(t, "/google.png", *user.AvatarURL)

		_, err = repository.GetUserByProviderID(ctx, entities.OAuthGoogle, "2")
		require.ErrorIs(t, err, repositories.ErrNotFound)
	})
}
