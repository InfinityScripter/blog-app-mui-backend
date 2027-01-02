// Package timeline keeps entries of the timeline of language models.
package timeline

import (
	"context"
	"errors"
	"regexp"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	timelinerepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/timeline"
)

const maxIDLength = 200

var kebabCase = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service works with timeline entries.
type Service interface {
	// GetModels returns all entries, the oldest release first.
	GetModels(ctx context.Context) ([]entities.TimelineModel, error)
	// SaveModel creates the entry or replaces the one with the same id.
	SaveModel(ctx context.Context, model entities.TimelineModel) (saved entities.TimelineModel, created bool, err error)
	DeleteModel(ctx context.Context, id string) error
}

type service struct {
	repository timelinerepo.Repository
}

// New creates the service.
func New(repository timelinerepo.Repository) Service {
	return &service{repository: repository}
}

func (s *service) GetModels(ctx context.Context) ([]entities.TimelineModel, error) {
	return s.repository.GetModels(ctx)
}

func (s *service) SaveModel(
	ctx context.Context,
	model entities.TimelineModel,
) (saved entities.TimelineModel, created bool, err error) {
	if err = checkID(model.ID); err != nil {
		return saved, false, err
	}

	if model.Capabilities == nil {
		model.Capabilities = []string{}
	}

	saved, created, err = s.repository.SaveModel(ctx, model)
	if errors.Is(err, repositories.ErrDuplicate) {
		return saved, false, apperr.Conflict("Another timeline model already uses this slug")
	}

	return saved, created, err
}

func (s *service) DeleteModel(ctx context.Context, id string) error {
	if err := checkID(id); err != nil {
		return err
	}

	err := s.repository.DeleteModel(ctx, id)
	if errors.Is(err, repositories.ErrNotFound) {
		return apperr.NotFound("Timeline model not found")
	}

	return err
}

func checkID(id string) error {
	if len(id) > maxIDLength || !kebabCase.MatchString(id) {
		return apperr.BadRequest("id: id must be kebab-case")
	}

	return nil
}
