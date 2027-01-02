// Package botowner finds the admin in whose name the news bot publishes.
package botowner

import (
	"context"
	"errors"
	"net/http"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	usersrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/users"
)

// Service finds the owner of the news bot.
type Service struct {
	repository usersrepo.Repository
	email      string
}

// New creates the service. email is the address of the owner.
func New(repository usersrepo.Repository, email string) *Service {
	return &Service{repository: repository, email: email}
}

// FindBotOwner returns the owner as the actor of the request.
func (s *Service) FindBotOwner(ctx context.Context) (*entities.Actor, error) {
	if s.email == "" {
		return nil, apperr.New(http.StatusInternalServerError, "OWNER_EMAIL is not configured")
	}

	owner, err := s.repository.GetUserByEmail(ctx, s.email)
	if err != nil && !errors.Is(err, repositories.ErrNotFound) {
		return nil, err
	}

	if owner.Role != entities.RoleAdmin {
		return nil, apperr.Unauthorized("Bot owner not found or not an admin")
	}

	return &entities.Actor{ID: owner.ID, Role: owner.Role, IsService: true}, nil
}
