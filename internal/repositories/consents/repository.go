// Package consents stores sign-ins through a provider that wait until the person agrees to the text about personal data.
// The profile itself is not stored: it travels encrypted in the token.
package consents

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

var (
	//go:embed queries/claim_challenge.sql
	claimChallengeQuery string
	//go:embed queries/create_challenge.sql
	createChallengeQuery string
	//go:embed queries/delete_challenge.sql
	deleteChallengeQuery string
	//go:embed queries/delete_expired_challenges.sql
	deleteExpiredChallengesQuery string
	//go:embed queries/has_challenge.sql
	hasChallengeQuery string
)

//go:generate go tool mockgen -source=repository.go -destination=mocks/repository.go -package=mocks

// Repository stores challenges by the hash of their token.
type Repository interface {
	CreateChallenge(ctx context.Context, tokenHash string, expiresAt time.Time) error
	DeleteExpiredChallenges(ctx context.Context) error
	// ClaimChallenge lets one request work with the challenge until claimExpiresAt.
	// repositories.ErrNotFound means that the challenge is over or that another request holds it.
	ClaimChallenge(ctx context.Context, tokenHash, claimID string, claimExpiresAt time.Time) error
	// HasChallenge tells whether the challenge waits, held by a request or not.
	HasChallenge(ctx context.Context, tokenHash string) (bool, error)
	// DeleteChallenge returns repositories.ErrNotFound when the claim belongs to another request.
	DeleteChallenge(ctx context.Context, tokenHash, claimID string) error
}

type repository struct {
	db *postgres.DB
}

// New creates the repository.
func New(db *postgres.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CreateChallenge(ctx context.Context, tokenHash string, expiresAt time.Time) error {
	_, err := postgres.Exec(ctx, r.db, createChallengeQuery, pgx.NamedArgs{"token_hash": tokenHash, "expires_at": expiresAt})
	if err != nil {
		return fmt.Errorf("consents repository: create challenge: %w", err)
	}

	return nil
}

func (r *repository) DeleteExpiredChallenges(ctx context.Context) error {
	if _, err := postgres.Exec(ctx, r.db, deleteExpiredChallengesQuery, nil); err != nil {
		return fmt.Errorf("consents repository: delete expired challenges: %w", err)
	}

	return nil
}

func (r *repository) ClaimChallenge(ctx context.Context, tokenHash, claimID string, claimExpiresAt time.Time) error {
	return r.change(ctx, "claim challenge", claimChallengeQuery, pgx.NamedArgs{
		"token_hash":       tokenHash,
		"claim_id":         claimID,
		"claim_expires_at": claimExpiresAt,
	})
}

func (r *repository) HasChallenge(ctx context.Context, tokenHash string) (bool, error) {
	exists, err := postgres.Value[bool](ctx, r.db, hasChallengeQuery, pgx.NamedArgs{"token_hash": tokenHash})
	if err != nil {
		return false, fmt.Errorf("consents repository: has challenge: %w", err)
	}

	return exists, nil
}

func (r *repository) DeleteChallenge(ctx context.Context, tokenHash, claimID string) error {
	return r.change(ctx, "delete challenge", deleteChallengeQuery, pgx.NamedArgs{"token_hash": tokenHash, "claim_id": claimID})
}

// change runs a query that must touch one row. action goes to the text of the error.
func (r *repository) change(ctx context.Context, action, query string, args pgx.NamedArgs) error {
	changed, err := postgres.Exec(ctx, r.db, query, args)
	if err == nil && changed == 0 {
		err = repositories.ErrNotFound
	}

	if err != nil {
		return fmt.Errorf("consents repository: %s: %w", action, err)
	}

	return nil
}
