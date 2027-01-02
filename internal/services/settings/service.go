// Package settings reads and changes feature flags.
package settings

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	settingsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/settings"
)

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service works with feature flags.
type Service interface {
	GetFlag(ctx context.Context, flag entities.Flag) (bool, error)
	GetFlags(ctx context.Context) (map[entities.Flag]bool, error)
	SetFlag(ctx context.Context, flag entities.Flag, enabled bool) error
}

type cached struct {
	enabled   bool
	expiresAt time.Time
}

type service struct {
	repository settingsrepo.Repository
	defaults   map[entities.Flag]bool
	// cacheTTL keeps the public routes away from the database.
	cacheTTL time.Duration

	mutex sync.Mutex
	cache map[entities.Flag]cached
}

// New creates the service. defaults has the first value of every flag.
func New(repository settingsrepo.Repository, defaults map[entities.Flag]bool, cacheTTL time.Duration) Service {
	return &service{
		repository: repository,
		defaults:   defaults,
		cacheTTL:   cacheTTL,
		cache:      make(map[entities.Flag]cached),
	}
}

func (s *service) GetFlag(ctx context.Context, flag entities.Flag) (bool, error) {
	if enabled, ok := s.fromCache(flag); ok {
		return enabled, nil
	}

	enabled, err := s.repository.GetFlag(ctx, flag)
	if errors.Is(err, repositories.ErrNotFound) {
		// The first read saves the default, so the admin page shows a stored value.
		enabled = s.defaults[flag]
		err = s.repository.SaveFlag(ctx, flag, enabled)
	}

	if err != nil {
		return false, err
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.cache[flag] = cached{enabled: enabled, expiresAt: time.Now().Add(s.cacheTTL)}

	return enabled, nil
}

func (s *service) GetFlags(ctx context.Context) (map[entities.Flag]bool, error) {
	flags := make(map[entities.Flag]bool, len(entities.AllFlags()))

	for _, flag := range entities.AllFlags() {
		enabled, err := s.GetFlag(ctx, flag)
		if err != nil {
			return nil, err
		}

		flags[flag] = enabled
	}

	return flags, nil
}

func (s *service) SetFlag(ctx context.Context, flag entities.Flag, enabled bool) error {
	if err := s.repository.SaveFlag(ctx, flag, enabled); err != nil {
		return err
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	delete(s.cache, flag)

	return nil
}

func (s *service) fromCache(flag entities.Flag) (enabled, ok bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	item, ok := s.cache[flag]

	return item.enabled, ok && time.Now().Before(item.expiresAt)
}
