// Package changelog keeps the list of model releases.
package changelog

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	changelogrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/changelog"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

const (
	defaultLimit = 50
	maxLimit     = 100
)

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service works with model releases.
type Service interface {
	// GetReleases returns one page, the newest releases first, and the number of all releases for the filter.
	GetReleases(ctx context.Context, filter entities.ModelReleaseFilter) ([]entities.ModelRelease, int, error)
	GetRelease(ctx context.Context, slug string) (entities.ModelRelease, error)
	// CreateRelease makes the slug from the vendor, the model and the version when the release has none.
	CreateRelease(ctx context.Context, release entities.ModelRelease) (entities.ModelRelease, error)
	// FindMissing returns the releases whose slugs are not in the database yet.
	FindMissing(ctx context.Context, releases []entities.ModelRelease) ([]entities.ModelRelease, error)
}

type service struct {
	repository changelogrepo.Repository
}

// New creates the service.
func New(repository changelogrepo.Repository) Service {
	return &service{repository: repository}
}

func (s *service) GetReleases(ctx context.Context, filter entities.ModelReleaseFilter) ([]entities.ModelRelease, int, error) {
	if filter.Limit < 0 || filter.Offset < 0 {
		return nil, 0, apperr.BadRequest("limit and offset must not be negative")
	}

	if filter.Limit == 0 {
		filter.Limit = defaultLimit
	}

	filter.Limit = min(filter.Limit, maxLimit)

	return s.repository.GetReleases(ctx, filter)
}

func (s *service) GetRelease(ctx context.Context, slug string) (entities.ModelRelease, error) {
	release, err := s.repository.GetReleaseBySlug(ctx, slug)
	if errors.Is(err, repositories.ErrNotFound) {
		return release, apperr.NotFound("Model release not found")
	}

	return release, err
}

func (s *service) CreateRelease(ctx context.Context, release entities.ModelRelease) (entities.ModelRelease, error) {
	release.ID = uuid.NewString()
	release.Slug = makeSlug(release)

	if release.Slug == "" {
		return release, apperr.BadRequest("slug: must have Latin letters or digits")
	}

	if release.Changes == nil {
		release.Changes = []string{}
	}

	created, err := s.repository.CreateRelease(ctx, release)
	if errors.Is(err, repositories.ErrDuplicate) {
		return created, apperr.Conflict("A release with this slug already exists")
	}

	return created, err
}

func (s *service) FindMissing(ctx context.Context, releases []entities.ModelRelease) ([]entities.ModelRelease, error) {
	slugs, err := s.repository.GetSlugs(ctx)
	if err != nil {
		return nil, err
	}

	known := make(map[string]bool, len(slugs))
	for _, slug := range slugs {
		known[slug] = true
	}

	var missing []entities.ModelRelease

	for _, release := range releases {
		if !known[makeSlug(release)] {
			missing = append(missing, release)
		}
	}

	return missing, nil
}

func makeSlug(release entities.ModelRelease) string {
	if release.Slug != "" {
		return utils.Slugify(release.Slug)
	}

	return utils.Slugify(release.Vendor + "-" + release.Model + "-" + release.Version)
}
