// Package sessions stores refresh tokens. It knows only their hashes.
package sessions

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

var (
	//go:embed queries/consume_token.sql
	consumeTokenQuery string
	//go:embed queries/create_token.sql
	createTokenQuery string
	//go:embed queries/revoke_family.sql
	revokeFamilyQuery string
	//go:embed queries/revoke_user_tokens.sql
	revokeUserTokensQuery string
)

//go:generate go tool mockgen -source=repository.go -destination=mocks/repository.go -package=mocks

// Repository stores refresh tokens.
type Repository interface {
	CreateToken(ctx context.Context, token entities.RefreshToken) error
	// ConsumeToken revokes a live token and returns it. It is one statement, so only one of two equal requests succeeds.
	// repositories.ErrNotFound means that the token is unknown or already used.
	ConsumeToken(ctx context.Context, tokenHash string) (entities.RefreshToken, error)
	// RevokeFamily revokes the token and all tokens that came before and after it.
	RevokeFamily(ctx context.Context, tokenHash string) error
	RevokeUserTokens(ctx context.Context, userID string) error
}

type repository struct {
	db *postgres.DB
}

// New creates the repository.
func New(db *postgres.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CreateToken(ctx context.Context, token entities.RefreshToken) error {
	_, err := postgres.Exec(ctx, r.db, createTokenQuery, pgx.NamedArgs{
		"id":         token.ID,
		"user_id":    token.UserID,
		"token_hash": token.TokenHash,
		"family_id":  token.FamilyID,
		"expires_at": token.ExpiresAt,
		"user_agent": token.UserAgent,
	})
	if err != nil {
		return fmt.Errorf("sessions repository: create token: %w", err)
	}

	return nil
}

func (r *repository) ConsumeToken(ctx context.Context, tokenHash string) (entities.RefreshToken, error) {
	token, err := postgres.Get[entities.RefreshToken](ctx, r.db, consumeTokenQuery, pgx.NamedArgs{"token_hash": tokenHash})
	if err != nil {
		return token, fmt.Errorf("sessions repository: consume token: %w", err)
	}

	return token, nil
}

func (r *repository) RevokeFamily(ctx context.Context, tokenHash string) error {
	if _, err := postgres.Exec(ctx, r.db, revokeFamilyQuery, pgx.NamedArgs{"token_hash": tokenHash}); err != nil {
		return fmt.Errorf("sessions repository: revoke family: %w", err)
	}

	return nil
}

func (r *repository) RevokeUserTokens(ctx context.Context, userID string) error {
	if _, err := postgres.Exec(ctx, r.db, revokeUserTokensQuery, pgx.NamedArgs{"user_id": userID}); err != nil {
		return fmt.Errorf("sessions repository: revoke user tokens: %w", err)
	}

	return nil
}
