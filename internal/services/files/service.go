// Package files keeps pictures that users upload.
package files

import (
	"context"
	"errors"
	"net/http"
	"path"

	"github.com/google/uuid"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	filesrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/files"
)

// MaxSize is the limit for one picture.
const MaxSize = 5 << 20

// Refusals of an upload.
var (
	ErrTooLarge  = apperr.New(http.StatusRequestEntityTooLarge, "File too large (max 5 MB)")
	ErrNoPicture = apperr.BadRequest("No valid image uploaded (allowed: JPEG, PNG, WebP, GIF, AVIF)")
)

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service works with uploaded pictures.
type Service interface {
	// SaveFile checks the picture, gives it an id and a unique name.
	SaveFile(ctx context.Context, file entities.File) (entities.File, error)
	GetFile(ctx context.Context, id string) (entities.File, error)
	// CheckFile fails when there is no such file. It does not read the content.
	CheckFile(ctx context.Context, id string) error
	// DeleteFile removes a file of this user.
	DeleteFile(ctx context.Context, id, userID string) error
}

type service struct {
	repository filesrepo.Repository
}

// New creates the service.
func New(repository filesrepo.Repository) Service {
	return &service{repository: repository}
}

func (s *service) SaveFile(ctx context.Context, file entities.File) (entities.File, error) {
	if len(file.Data) > MaxSize {
		return file, ErrTooLarge
	}

	// The type comes from the client, so the content must be a picture too.
	if !IsPicture(file.ContentType) || !IsPicture(detectType(file.Data)) {
		return file, ErrNoPicture
	}

	file.ID = uuid.NewString()
	file.Name = uuid.NewString() + path.Ext(file.OriginalName)

	return file, s.repository.CreateFile(ctx, file)
}

func (s *service) GetFile(ctx context.Context, id string) (entities.File, error) {
	file, err := s.repository.GetFile(ctx, id)

	return file, explain(err)
}

func (s *service) CheckFile(ctx context.Context, id string) error {
	_, err := s.repository.GetOwnerID(ctx, id)

	return explain(err)
}

func (s *service) DeleteFile(ctx context.Context, id, userID string) error {
	ownerID, err := s.repository.GetOwnerID(ctx, id)
	if err != nil {
		return explain(err)
	}

	if ownerID != userID {
		return apperr.Forbidden("Нет доступа к удалению данного файла")
	}

	return s.repository.DeleteFile(ctx, id)
}

func explain(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return apperr.NotFound("File not found")
	}

	return err
}
