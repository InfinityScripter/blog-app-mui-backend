package dogs

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

var (
	//go:embed queries/get_client_by_token.sql
	getClientByTokenQuery string
	//go:embed queries/get_client_by_telegram_id.sql
	getClientByTelegramIDQuery string
	//go:embed queries/link_telegram.sql
	linkTelegramQuery string
)

func (r *repository) GetClientByToken(ctx context.Context, accessToken string) (entities.DogsClient, error) {
	client, err := postgres.Get[entities.DogsClient](ctx, r.db, getClientByTokenQuery, pgx.NamedArgs{"access_token": accessToken})
	if err != nil {
		return entities.DogsClient{}, fmt.Errorf("dogs repository: get client by token: %w", err)
	}

	return client, nil
}

func (r *repository) GetClientByTelegramID(ctx context.Context, telegramUserID string) (entities.DogsClient, error) {
	client, err := postgres.Get[entities.DogsClient](
		ctx,
		r.db,
		getClientByTelegramIDQuery,
		pgx.NamedArgs{"telegram_user_id": telegramUserID},
	)
	if err != nil {
		return entities.DogsClient{}, fmt.Errorf("dogs repository: get client by telegram id: %w", err)
	}

	return client, nil
}

func (r *repository) LinkTelegram(ctx context.Context, accessToken, telegramUserID string) (entities.DogsClient, error) {
	client, err := postgres.Get[entities.DogsClient](
		ctx,
		r.db,
		linkTelegramQuery,
		pgx.NamedArgs{"access_token": accessToken, "telegram_user_id": telegramUserID},
	)
	if err != nil {
		return entities.DogsClient{}, fmt.Errorf("dogs repository: link telegram: %w", err)
	}

	return client, nil
}
