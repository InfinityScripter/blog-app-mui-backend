// Package users lets an admin work with accounts.
package users

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	usersrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/users"
)

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service works with all accounts.
type Service interface {
	// GetUsers returns all accounts, the newest first.
	GetUsers(ctx context.Context) ([]entities.User, error)
	// DeleteUser removes an account together with everything that belongs to it. An unknown id is not an error.
	DeleteUser(ctx context.Context, adminID, userID string) error
}

type service struct {
	users usersrepo.Repository
}

// New creates the service.
func New(users usersrepo.Repository) Service {
	return &service{users: users}
}

func (s *service) GetUsers(ctx context.Context) ([]entities.User, error) {
	return s.users.GetUsers(ctx)
}

func (s *service) DeleteUser(ctx context.Context, adminID, userID string) error {
	if adminID == userID {
		return apperr.BadRequest("Cannot delete your own account")
	}

	return s.users.DeleteUser(ctx, userID)
}
