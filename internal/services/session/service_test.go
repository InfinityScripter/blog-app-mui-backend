package session

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	sessionsmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/sessions/mocks"
	usersmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/users/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/token"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

func TestRefresh(t *testing.T) {
	var (
		now          = time.Now()
		broken       = errors.New("database is down")
		unauthorized = apperr.Unauthorized("Unauthorized")
		good         = entities.User{
			ID:                         "user-1",
			PersonalDataConsentAt:      &now,
			PersonalDataConsentVersion: new(entities.PersonalDataConsentVersion),
		}
		locked = good
	)

	locked.IsLocked = true

	cases := []struct {
		name       string
		consumeErr error
		expiresIn  time.Duration
		user       entities.User
		userErr    error
		revokes    bool
		revokeErr  error
		want       error
	}{
		{name: "continues", expiresIn: time.Hour, user: good},
		{name: "used or unknown token", consumeErr: repositories.ErrNotFound, revokes: true, want: unauthorized},
		{name: "used token and no database", consumeErr: repositories.ErrNotFound, revokes: true, revokeErr: broken, want: broken},
		{name: "no database", consumeErr: broken, want: broken},
		{name: "expired", expiresIn: -time.Second, want: unauthorized},
		{name: "deleted account", expiresIn: time.Hour, userErr: repositories.ErrNotFound, revokes: true, want: unauthorized},
		{name: "locked account", expiresIn: time.Hour, user: locked, revokes: true, want: ErrAccountLocked},
		{name: "no consent", expiresIn: time.Hour, user: entities.User{ID: "user-1"}, revokes: true, want: ErrConsentRequired},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// arrange
			controller := gomock.NewController(t)
			sessions, users := sessionsmocks.NewMockRepository(controller), usersmocks.NewMockRepository(controller)
			hash := utils.HashToken("refresh")

			sessions.EXPECT().ConsumeToken(gomock.Any(), hash).Return(entities.RefreshToken{
				UserID: "user-1", FamilyID: "family-1", ExpiresAt: now.Add(tc.expiresIn),
			}, tc.consumeErr)

			if tc.expiresIn > 0 {
				users.EXPECT().GetUserByID(gomock.Any(), "user-1").Return(tc.user, tc.userErr)
			}

			if tc.revokes {
				sessions.EXPECT().RevokeFamily(gomock.Any(), hash).Return(tc.revokeErr)
			}

			var created entities.RefreshToken

			if tc.want == nil {
				sessions.EXPECT().CreateToken(gomock.Any(), gomock.Any()).Do(func(_ any, token entities.RefreshToken) { created = token })
			}

			service := New(sessions, users, token.New("secret", time.Minute), 30*24*time.Hour)

			// act
			session, _, err := service.Refresh(t.Context(), "refresh")

			// assert
			if tc.want != nil {
				require.Equal(t, tc.want, err)
				require.Empty(t, session)

				return
			}

			require.NoError(t, err)
			require.Equal(t, "family-1", created.FamilyID)
			require.Equal(t, utils.HashToken(session.RefreshToken), created.TokenHash)
			require.WithinDuration(t, now.Add(30*24*time.Hour), created.ExpiresAt, time.Minute)
		})
	}
}
