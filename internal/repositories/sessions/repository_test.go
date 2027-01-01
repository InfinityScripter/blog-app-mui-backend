package sessions_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres/postgrestest"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/sessions"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/users"
)

func TestTokens(t *testing.T) {
	db := postgrestest.New(t, postgrestest.Blog)
	repository := sessions.New(db)
	ctx := t.Context()

	require.NoError(t, users.New(db).CreateUser(ctx, entities.User{ID: "ann", Email: "ann@example.com", Role: entities.RoleUser}))

	create := func(t *testing.T, hash, family string) {
		t.Helper()

		require.NoError(t, repository.CreateToken(t.Context(), entities.RefreshToken{
			ID: hash, UserID: "ann", TokenHash: hash, FamilyID: family, ExpiresAt: time.Now().Add(time.Hour),
		}))
	}

	t.Run("equal requests use a token once", func(t *testing.T) {
		create(t, "contested", "contested")

		var (
			group sync.WaitGroup
			wins  atomic.Int32
		)

		for range 8 {
			group.Go(func() {
				if _, err := repository.ConsumeToken(ctx, "contested"); err == nil {
					wins.Add(1)
				}
			})
		}

		group.Wait()
		require.EqualValues(t, 1, wins.Load())
	})

	t.Run("a family is revoked by any of its tokens", func(t *testing.T) {
		create(t, "first", "family")
		create(t, "second", "family")
		create(t, "another", "another family")

		_, err := repository.ConsumeToken(ctx, "first")
		require.NoError(t, err)
		require.NoError(t, repository.RevokeFamily(ctx, "first"))

		_, err = repository.ConsumeToken(ctx, "second")
		require.ErrorIs(t, err, repositories.ErrNotFound)

		_, err = repository.ConsumeToken(ctx, "another")
		require.NoError(t, err)
	})
}
