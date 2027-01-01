package newsletter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres/postgrestest"
)

func TestSubscriptionLife(t *testing.T) {
	repository := New(postgrestest.New(t, postgrestest.Blog))
	ctx := t.Context()
	request := func(id, email string, expiresAt time.Time) entities.SubscriptionRequest {
		return entities.SubscriptionRequest{
			ID:               id,
			Email:            email,
			ConfirmToken:     "confirm-" + id,
			ConfirmExpiresAt: expiresAt,
			UnsubscribeToken: "unsubscribe-" + id,
			ConsentVersion:   "2026-07-22",
		}
	}
	tomorrow := time.Now().Add(24 * time.Hour)

	first, err := repository.SaveRequest(ctx, request("1", "Reader@example.com", tomorrow))
	require.NoError(t, err)
	require.Equal(t, entities.SubscriberPending, first.Status)

	// The same address in another letter case keeps its row and gets a new token.
	second, err := repository.SaveRequest(ctx, request("2", "reader@example.com", tomorrow))
	require.NoError(t, err)
	require.Equal(t, first, second)

	_, err = repository.Confirm(ctx, "confirm-1")
	require.ErrorIs(t, err, repositories.ErrNotFound)

	confirmed, err := repository.Confirm(ctx, "confirm-2")
	require.NoError(t, err)
	require.Equal(t, entities.SubscriberConfirmed, confirmed.Status)
	require.NotNil(t, confirmed.ConfirmedAt)

	// One more request does not take the subscription away.
	third, err := repository.SaveRequest(ctx, request("3", "reader@example.com", tomorrow))
	require.NoError(t, err)
	require.Equal(t, confirmed, third)

	_, err = repository.GetConfirmExpiration(ctx, "confirm-3")
	require.ErrorIs(t, err, repositories.ErrNotFound)

	// The link in old letters still works.
	email, err := repository.Unsubscribe(ctx, "unsubscribe-1")
	require.NoError(t, err)
	require.Equal(t, "Reader@example.com", email)

	again, err := repository.SaveRequest(ctx, request("4", "reader@example.com", tomorrow))
	require.NoError(t, err)
	require.Equal(t, entities.SubscriberPending, again.Status)
	require.Nil(t, again.ConfirmedAt)
}

func TestDeleteExpiredRequests(t *testing.T) {
	repository := New(postgrestest.New(t, postgrestest.Blog))
	ctx := t.Context()

	for name, expiresAt := range map[string]time.Time{
		"old":   time.Now().Add(-time.Minute),
		"fresh": time.Now().Add(time.Minute),
	} {
		_, err := repository.SaveRequest(ctx, entities.SubscriptionRequest{
			ID: name, Email: name + "@example.com", ConfirmToken: name, ConfirmExpiresAt: expiresAt, UnsubscribeToken: name,
		})
		require.NoError(t, err)
	}

	require.NoError(t, repository.DeleteExpiredRequests(ctx))

	_, err := repository.GetConfirmExpiration(ctx, "old")
	require.ErrorIs(t, err, repositories.ErrNotFound)

	_, err = repository.GetConfirmExpiration(ctx, "fresh")
	require.NoError(t, err)
}
