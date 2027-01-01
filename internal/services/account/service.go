// Package account lets a signed-in user change the own account.
package account

import (
	"context"
	"errors"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	usersrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/users"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// errUserNotFound answers to a change when the account was deleted but its access token still works.
var errUserNotFound = apperr.Unauthorized("Пользователь не найден")

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service changes one account.
type Service interface {
	GetUser(ctx context.Context, userID string) (entities.User, error)
	SetName(ctx context.Context, userID, name string) (entities.User, error)
	// SetAvatar removes the picture when the address is nil.
	SetAvatar(ctx context.Context, userID string, avatarURL *string) (entities.User, error)
	ChangePassword(ctx context.Context, userID, currentPassword, newPassword string) error
}

type service struct {
	users usersrepo.Repository
}

// New creates the service.
func New(users usersrepo.Repository) Service {
	return &service{users: users}
}

func (s *service) GetUser(ctx context.Context, userID string) (entities.User, error) {
	user, err := s.users.GetUserByID(ctx, userID)
	if errors.Is(err, repositories.ErrNotFound) {
		return user, apperr.Unauthorized("Invalid authorization token")
	}

	return user, err
}

func (s *service) SetName(ctx context.Context, userID, name string) (entities.User, error) {
	if err := s.users.SetName(ctx, userID, name); err != nil {
		return entities.User{}, explain(err)
	}

	return s.GetUser(ctx, userID)
}

func (s *service) SetAvatar(ctx context.Context, userID string, avatarURL *string) (entities.User, error) {
	if err := s.users.SetAvatar(ctx, userID, avatarURL); err != nil {
		return entities.User{}, explain(err)
	}

	return s.GetUser(ctx, userID)
}

func (s *service) ChangePassword(ctx context.Context, userID, currentPassword, newPassword string) error {
	user, err := s.users.GetUserByID(ctx, userID)
	if err != nil {
		return explain(err)
	}

	// People who came through Google or Yandex have no password.
	if user.PasswordHash == nil {
		return apperr.BadRequest("Cannot change password: no password is set for this account")
	}

	if !utils.MatchesPassword(*user.PasswordHash, currentPassword) {
		return apperr.BadRequest("Current password is incorrect")
	}

	hash, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}

	return explain(s.users.SetPassword(ctx, userID, hash))
}

func explain(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return errUserNotFound
	}

	return err
}
