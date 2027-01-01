// Package users stores accounts of the blog.
package users

import (
	"context"
	_ "embed"
	"fmt"
	"maps"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

var (
	//go:embed queries/add_failed_login.sql
	addFailedLoginQuery string
	//go:embed queries/clear_credentials.sql
	clearCredentialsQuery string
	//go:embed queries/clear_failed_logins.sql
	clearFailedLoginsQuery string
	//go:embed queries/confirm_email.sql
	confirmEmailQuery string
	//go:embed queries/create_user.sql
	createUserQuery string
	//go:embed queries/delete_user.sql
	deleteUserQuery string
	//go:embed queries/get_user_by_email.sql
	getUserByEmailQuery string
	//go:embed queries/get_user_by_id.sql
	getUserByIDQuery string
	//go:embed queries/get_user_by_provider_id.sql
	getUserByProviderIDQuery string
	//go:embed queries/get_users.sql
	getUsersQuery string
	//go:embed queries/get_users_by_ids.sql
	getUsersByIDsQuery string
	//go:embed queries/link_oauth_account.sql
	linkOAuthAccountQuery string
	//go:embed queries/reset_password.sql
	resetPasswordQuery string
	//go:embed queries/save_consent.sql
	saveConsentQuery string
	//go:embed queries/set_avatar.sql
	setAvatarQuery string
	//go:embed queries/set_name.sql
	setNameQuery string
	//go:embed queries/set_password.sql
	setPasswordQuery string
	//go:embed queries/set_reset_code.sql
	setResetCodeQuery string
	//go:embed queries/set_verification_code.sql
	setVerificationCodeQuery string
)

//go:generate go tool mockgen -source=repository.go -destination=mocks/repository.go -package=mocks

// Repository stores accounts. A missing account is repositories.ErrNotFound.
type Repository interface {
	// GetUserByEmail ignores the letter case.
	GetUserByEmail(ctx context.Context, email string) (entities.User, error)
	GetUserByID(ctx context.Context, id string) (entities.User, error)
	// GetUsersByIDs returns the accounts that exist, in any order.
	GetUsersByIDs(ctx context.Context, ids []string) ([]entities.User, error)
	GetUserByProviderID(ctx context.Context, provider entities.OAuthProvider, providerUserID string) (entities.User, error)
	// GetUsers returns all accounts, the newest first.
	GetUsers(ctx context.Context) ([]entities.User, error)
	// CreateUser returns repositories.ErrDuplicate when the address is taken.
	CreateUser(ctx context.Context, user entities.User) error
	// DeleteUser does nothing when there is no such account.
	DeleteUser(ctx context.Context, id string) error

	SetName(ctx context.Context, id, name string) error
	// SetAvatar removes the picture when the address is nil.
	SetAvatar(ctx context.Context, id string, avatarURL *string) error
	SetPassword(ctx context.Context, id, passwordHash string) error
	SetVerificationCode(ctx context.Context, id, code string, expires time.Time) error
	// ConfirmEmail also removes the code.
	ConfirmEmail(ctx context.Context, id string) error
	SetResetCode(ctx context.Context, id, code string, expires time.Time) error
	// ResetPassword saves the password, removes the code and unlocks the account.
	ResetPassword(ctx context.Context, id, passwordHash string) error
	// AddFailedLogin counts a wrong password and locks the account when there are maxAttempts of them.
	AddFailedLogin(ctx context.Context, id string, maxAttempts int) error
	ClearFailedLogins(ctx context.Context, id string) error
	SaveConsent(ctx context.Context, id, version string) error
	// LinkOAuthAccount connects the account with a provider, confirms the address and fills an empty name and avatar.
	LinkOAuthAccount(ctx context.Context, id string, profile entities.OAuthProfile) error
	// ClearCredentials removes the password, all codes and the name.
	ClearCredentials(ctx context.Context, id string) error
}

type repository struct {
	db *postgres.DB
}

// New creates the repository.
func New(db *postgres.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetUserByEmail(ctx context.Context, email string) (entities.User, error) {
	user, err := postgres.Get[entities.User](ctx, r.db, getUserByEmailQuery, pgx.NamedArgs{"email": email})
	if err != nil {
		return user, fmt.Errorf("users repository: get user by email: %w", err)
	}

	return user, nil
}

func (r *repository) GetUserByID(ctx context.Context, id string) (entities.User, error) {
	user, err := postgres.Get[entities.User](ctx, r.db, getUserByIDQuery, pgx.NamedArgs{"id": id})
	if err != nil {
		return user, fmt.Errorf("users repository: get user by id: %w", err)
	}

	return user, nil
}

func (r *repository) GetUsersByIDs(ctx context.Context, ids []string) ([]entities.User, error) {
	users, err := postgres.Select[entities.User](ctx, r.db, getUsersByIDsQuery, pgx.NamedArgs{"ids": ids})
	if err != nil {
		return nil, fmt.Errorf("users repository: get users by ids: %w", err)
	}

	return users, nil
}

func (r *repository) GetUserByProviderID(
	ctx context.Context,
	provider entities.OAuthProvider,
	providerUserID string,
) (entities.User, error) {
	user, err := postgres.Get[entities.User](ctx, r.db, getUserByProviderIDQuery, pgx.NamedArgs{
		"provider":         string(provider),
		"provider_user_id": providerUserID,
	})
	if err != nil {
		return user, fmt.Errorf("users repository: get user by provider id: %w", err)
	}

	return user, nil
}

func (r *repository) GetUsers(ctx context.Context) ([]entities.User, error) {
	users, err := postgres.Select[entities.User](ctx, r.db, getUsersQuery, nil)
	if err != nil {
		return nil, fmt.Errorf("users repository: get users: %w", err)
	}

	return users, nil
}

func (r *repository) CreateUser(ctx context.Context, user entities.User) error {
	_, err := postgres.Exec(ctx, r.db, createUserQuery, pgx.NamedArgs{
		"id":                            user.ID,
		"name":                          user.Name,
		"email":                         user.Email,
		"password_hash":                 user.PasswordHash,
		"role":                          user.Role,
		"is_email_verified":             user.IsEmailVerified,
		"email_verification_code":       user.EmailVerificationCode,
		"email_verification_expires":    user.EmailVerificationExpires,
		"personal_data_consent_at":      user.PersonalDataConsentAt,
		"personal_data_consent_version": user.PersonalDataConsentVersion,
	})
	if err != nil {
		return fmt.Errorf("users repository: create user: %w", err)
	}

	return nil
}

func (r *repository) DeleteUser(ctx context.Context, id string) error {
	if _, err := postgres.Exec(ctx, r.db, deleteUserQuery, pgx.NamedArgs{"id": id}); err != nil {
		return fmt.Errorf("users repository: delete user: %w", err)
	}

	return nil
}

func (r *repository) SetName(ctx context.Context, id, name string) error {
	return r.update(ctx, "set name", setNameQuery, id, pgx.NamedArgs{"name": name})
}

func (r *repository) SetAvatar(ctx context.Context, id string, avatarURL *string) error {
	return r.update(ctx, "set avatar", setAvatarQuery, id, pgx.NamedArgs{"avatar_url": avatarURL})
}

func (r *repository) SetPassword(ctx context.Context, id, passwordHash string) error {
	return r.update(ctx, "set password", setPasswordQuery, id, pgx.NamedArgs{"password_hash": passwordHash})
}

func (r *repository) SetVerificationCode(ctx context.Context, id, code string, expires time.Time) error {
	return r.update(ctx, "set verification code", setVerificationCodeQuery, id, pgx.NamedArgs{"code": code, "expires": expires})
}

func (r *repository) ConfirmEmail(ctx context.Context, id string) error {
	return r.update(ctx, "confirm email", confirmEmailQuery, id, nil)
}

func (r *repository) SetResetCode(ctx context.Context, id, code string, expires time.Time) error {
	return r.update(ctx, "set reset code", setResetCodeQuery, id, pgx.NamedArgs{"code": code, "expires": expires})
}

func (r *repository) ResetPassword(ctx context.Context, id, passwordHash string) error {
	return r.update(ctx, "reset password", resetPasswordQuery, id, pgx.NamedArgs{"password_hash": passwordHash})
}

func (r *repository) AddFailedLogin(ctx context.Context, id string, maxAttempts int) error {
	return r.update(ctx, "add failed login", addFailedLoginQuery, id, pgx.NamedArgs{"max_attempts": maxAttempts})
}

func (r *repository) ClearFailedLogins(ctx context.Context, id string) error {
	return r.update(ctx, "clear failed logins", clearFailedLoginsQuery, id, nil)
}

func (r *repository) SaveConsent(ctx context.Context, id, version string) error {
	return r.update(ctx, "save consent", saveConsentQuery, id, pgx.NamedArgs{"version": version})
}

func (r *repository) LinkOAuthAccount(ctx context.Context, id string, profile entities.OAuthProfile) error {
	return r.update(ctx, "link oauth account", linkOAuthAccountQuery, id, pgx.NamedArgs{
		"provider":         string(profile.Provider),
		"provider_user_id": profile.ProviderUserID,
		"name":             profile.Name,
		"avatar_url":       profile.AvatarURL,
	})
}

func (r *repository) ClearCredentials(ctx context.Context, id string) error {
	return r.update(ctx, "clear credentials", clearCredentialsQuery, id, nil)
}

// update changes one account. action goes to the text of the error.
func (r *repository) update(ctx context.Context, action, query, id string, values pgx.NamedArgs) error {
	args := pgx.NamedArgs{"id": id}
	maps.Copy(args, values)

	changed, err := postgres.Exec(ctx, r.db, query, args)
	if err == nil && changed == 0 {
		err = repositories.ErrNotFound
	}

	if err != nil {
		return fmt.Errorf("users repository: %s: %w", action, err)
	}

	return nil
}
