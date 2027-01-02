package oauth

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/oauth"
	clientmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/clients/oauth/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	consentsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/consents"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres/postgrestest"
	usersrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/users"
	sessionmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/services/session/mocks"
)

func TestAuthorizeURLNeedsConfiguration(t *testing.T) {
	client := clientmocks.NewMockClient(gomock.NewController(t))
	client.EXPECT().IsConfigured().Return(false)

	service, err := New(Dependencies{Clients: map[entities.OAuthProvider]oauth.Client{entities.OAuthYandex: client}})
	require.NoError(t, err)

	_, err = service.AuthorizeURL(entities.OAuthYandex, "state")

	require.Equal(t, apperr.New(http.StatusInternalServerError, "Yandex OAuth is not configured"), err)
}

// A failure after the account is saved must leave neither the account nor a used consent token.
func TestAcceptConsentIsOneTransaction(t *testing.T) {
	broken := errors.New("database is down")

	cases := []struct {
		name string
		// open runs instead of the service of sessions, after the account is saved.
		open func(ctx context.Context, db *postgres.DB) error
		want error
	}{
		{
			name: "no session",
			open: func(context.Context, *postgres.DB) error { return broken },
			want: broken,
		},
		{
			name: "another request took the token over",
			open: func(ctx context.Context, db *postgres.DB) error {
				_, err := postgres.Exec(ctx, db, "UPDATE oauth_consent_challenges SET claim_id = 'another'", nil)

				return err
			},
			want: apperr.Conflict("Не удалось завершить OAuth-согласие, повторите попытку"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// arrange
			db := postgrestest.New(t, postgrestest.Blog)
			controller := gomock.NewController(t)
			client := clientmocks.NewMockClient(controller)
			sessions := sessionmocks.NewMockService(controller)

			service, err := New(Dependencies{
				Clients:    map[entities.OAuthProvider]oauth.Client{entities.OAuthGoogle: client},
				Users:      usersrepo.New(db),
				Consents:   consentsrepo.New(db),
				Sessions:   sessions,
				Transactor: db,
				Secret:     "secret",
			})
			require.NoError(t, err)

			profile := entities.OAuthProfile{Provider: entities.OAuthGoogle, ProviderUserID: "1", Email: "a@b.com", Name: "Ann"}

			client.EXPECT().GetProfile(gomock.Any(), "code").Return(profile, nil)
			sessions.EXPECT().Open(gomock.Any(), gomock.Any()).
				DoAndReturn(func(context.Context, entities.User) (entities.Session, error) {
					// The context of the test is outside the transaction.
					return entities.Session{}, tc.open(t.Context(), db)
				})

			result, err := service.SignIn(t.Context(), entities.OAuthGoogle, "code")
			require.NoError(t, err)

			// act
			_, _, err = service.AcceptConsent(t.Context(), result.ConsentToken)

			// assert
			require.Equal(t, tc.want, err)
			require.Zero(t, count(t.Context(), t, db, "SELECT COUNT(*) FROM users"))
			require.Equal(t, 1, count(t.Context(), t, db, "SELECT COUNT(*) FROM oauth_consent_challenges"))
		})
	}
}

func count(ctx context.Context, t *testing.T, db *postgres.DB, query string) int {
	t.Helper()

	number, err := postgres.Value[int](ctx, db, query, nil)
	require.NoError(t, err)

	return number
}
