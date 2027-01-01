package dogs

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

var (
	//go:embed queries/save_subscription.sql
	saveSubscriptionQuery string
	//go:embed queries/get_subscriptions.sql
	getSubscriptionsQuery string
	//go:embed queries/delete_client_subscription.sql
	deleteClientSubscriptionQuery string
	//go:embed queries/delete_subscription.sql
	deleteSubscriptionQuery string
)

func (r *repository) SaveSubscription(ctx context.Context, clientID string, subscription entities.DogsPushSubscription) error {
	_, err := postgres.Exec(ctx, r.db, saveSubscriptionQuery, pgx.NamedArgs{
		"id":        uuid.NewString(),
		"client_id": clientID,
		"endpoint":  subscription.Endpoint,
		"p256dh":    subscription.P256dh,
		"auth":      subscription.Auth,
	})
	if err != nil {
		return fmt.Errorf("dogs repository: save subscription: %w", err)
	}

	return nil
}

func (r *repository) GetSubscriptions(ctx context.Context, clientID string) ([]entities.DogsPushSubscription, error) {
	subscriptions, err := postgres.Select[entities.DogsPushSubscription](
		ctx,
		r.db,
		getSubscriptionsQuery,
		pgx.NamedArgs{"client_id": clientID},
	)
	if err != nil {
		return nil, fmt.Errorf("dogs repository: get subscriptions: %w", err)
	}

	return subscriptions, nil
}

func (r *repository) DeleteClientSubscription(ctx context.Context, accessToken, endpoint string) error {
	if _, err := postgres.Exec(
		ctx,
		r.db,
		deleteClientSubscriptionQuery,
		pgx.NamedArgs{"access_token": accessToken, "endpoint": endpoint},
	); err != nil {
		return fmt.Errorf("dogs repository: delete client subscription: %w", err)
	}

	return nil
}

func (r *repository) DeleteSubscription(ctx context.Context, endpoint string) error {
	if _, err := postgres.Exec(ctx, r.db, deleteSubscriptionQuery, pgx.NamedArgs{"endpoint": endpoint}); err != nil {
		return fmt.Errorf("dogs repository: delete subscription: %w", err)
	}

	return nil
}
