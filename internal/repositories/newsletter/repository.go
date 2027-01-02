// Package newsletter stores subscribers.
package newsletter

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

var (
	//go:embed queries/save_request.sql
	saveRequestQuery string
	//go:embed queries/delete_expired_requests.sql
	deleteExpiredRequestsQuery string
	//go:embed queries/get_confirm_expiration.sql
	getConfirmExpirationQuery string
	//go:embed queries/confirm_subscriber.sql
	confirmSubscriberQuery string
	//go:embed queries/delete_request.sql
	deleteRequestQuery string
	//go:embed queries/unsubscribe.sql
	unsubscribeQuery string
	//go:embed queries/get_recipients.sql
	getRecipientsQuery string
)

//go:generate go tool mockgen -source=repository.go -destination=mocks/repository.go -package=mocks

// Repository stores subscribers. An unknown token is repositories.ErrNotFound.
type Repository interface {
	// SaveRequest saves an address that waits for the confirmation, or renews the token of a known address.
	// The address of a confirmed subscriber keeps its status, look at the result.
	SaveRequest(ctx context.Context, request entities.SubscriptionRequest) (entities.Subscriber, error)
	// DeleteExpiredRequests removes addresses that nobody has confirmed in time.
	DeleteExpiredRequests(ctx context.Context) error
	// GetConfirmExpiration returns nil when the token has no time limit.
	GetConfirmExpiration(ctx context.Context, confirmToken string) (*time.Time, error)
	// Confirm makes the token useless, so the link works once.
	Confirm(ctx context.Context, confirmToken string) (entities.Subscriber, error)
	// DeleteRequest removes the address with this token when it is still not confirmed.
	DeleteRequest(ctx context.Context, confirmToken string) error
	// Unsubscribe returns the address.
	Unsubscribe(ctx context.Context, unsubscribeToken string) (string, error)
	// GetRecipients returns all confirmed subscribers.
	GetRecipients(ctx context.Context) ([]entities.DigestRecipient, error)
}

type repository struct {
	db *postgres.DB
}

// New creates the repository.
func New(db *postgres.DB) Repository {
	return &repository{db: db}
}

func (r *repository) SaveRequest(ctx context.Context, request entities.SubscriptionRequest) (entities.Subscriber, error) {
	subscriber, err := postgres.Get[entities.Subscriber](ctx, r.db, saveRequestQuery, pgx.NamedArgs{
		"id":                 request.ID,
		"email":              request.Email,
		"confirm_token":      request.ConfirmToken,
		"confirm_expires_at": request.ConfirmExpiresAt,
		"unsubscribe_token":  request.UnsubscribeToken,
		"consent_version":    request.ConsentVersion,
	})
	if err != nil {
		return subscriber, fmt.Errorf("newsletter repository: save request: %w", err)
	}

	return subscriber, nil
}

func (r *repository) DeleteExpiredRequests(ctx context.Context) error {
	if _, err := postgres.Exec(ctx, r.db, deleteExpiredRequestsQuery, nil); err != nil {
		return fmt.Errorf("newsletter repository: delete expired requests: %w", err)
	}

	return nil
}

func (r *repository) GetConfirmExpiration(ctx context.Context, confirmToken string) (*time.Time, error) {
	expiresAt, err := postgres.Value[*time.Time](ctx, r.db, getConfirmExpirationQuery, pgx.NamedArgs{"token": confirmToken})
	if err != nil {
		return nil, fmt.Errorf("newsletter repository: get confirm expiration: %w", err)
	}

	return expiresAt, nil
}

func (r *repository) Confirm(ctx context.Context, confirmToken string) (entities.Subscriber, error) {
	subscriber, err := postgres.Get[entities.Subscriber](ctx, r.db, confirmSubscriberQuery, pgx.NamedArgs{"token": confirmToken})
	if err != nil {
		return subscriber, fmt.Errorf("newsletter repository: confirm: %w", err)
	}

	return subscriber, nil
}

func (r *repository) DeleteRequest(ctx context.Context, confirmToken string) error {
	if _, err := postgres.Exec(ctx, r.db, deleteRequestQuery, pgx.NamedArgs{"token": confirmToken}); err != nil {
		return fmt.Errorf("newsletter repository: delete request: %w", err)
	}

	return nil
}

func (r *repository) Unsubscribe(ctx context.Context, unsubscribeToken string) (string, error) {
	email, err := postgres.Value[string](ctx, r.db, unsubscribeQuery, pgx.NamedArgs{"token": unsubscribeToken})
	if err != nil {
		return "", fmt.Errorf("newsletter repository: unsubscribe: %w", err)
	}

	return email, nil
}

func (r *repository) GetRecipients(ctx context.Context) ([]entities.DigestRecipient, error) {
	recipients, err := postgres.Select[entities.DigestRecipient](ctx, r.db, getRecipientsQuery, nil)
	if err != nil {
		return nil, fmt.Errorf("newsletter repository: get recipients: %w", err)
	}

	return recipients, nil
}
