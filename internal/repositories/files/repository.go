// Package files stores uploaded pictures in the database.
package files

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

var (
	//go:embed queries/create_file.sql
	createFileQuery string
	//go:embed queries/get_file.sql
	getFileQuery string
	//go:embed queries/get_owner_id.sql
	getOwnerIDQuery string
	//go:embed queries/delete_file.sql
	deleteFileQuery string
)

//go:generate go tool mockgen -source=repository.go -destination=mocks/repository.go -package=mocks

// Repository stores files. A missing file is repositories.ErrNotFound.
type Repository interface {
	CreateFile(ctx context.Context, file entities.File) error
	GetFile(ctx context.Context, id string) (entities.File, error)
	// GetOwnerID does not read the content of the file.
	GetOwnerID(ctx context.Context, id string) (string, error)
	DeleteFile(ctx context.Context, id string) error
}

type repository struct {
	db *postgres.DB
}

// New creates the repository.
func New(db *postgres.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CreateFile(ctx context.Context, file entities.File) error {
	_, err := postgres.Exec(ctx, r.db, createFileQuery, pgx.NamedArgs{
		"id":           file.ID,
		"filename":     file.Name,
		"originalname": file.OriginalName,
		"mimetype":     file.ContentType,
		"size":         len(file.Data),
		"data":         file.Data,
		"user_id":      file.OwnerID,
	})
	if err != nil {
		return fmt.Errorf("files repository: create file: %w", err)
	}

	return nil
}

func (r *repository) GetFile(ctx context.Context, id string) (entities.File, error) {
	file, err := postgres.Get[entities.File](ctx, r.db, getFileQuery, pgx.NamedArgs{"id": id})
	if err != nil {
		return file, fmt.Errorf("files repository: get file: %w", err)
	}

	return file, nil
}

func (r *repository) GetOwnerID(ctx context.Context, id string) (string, error) {
	ownerID, err := postgres.Value[string](ctx, r.db, getOwnerIDQuery, pgx.NamedArgs{"id": id})
	if err != nil {
		return "", fmt.Errorf("files repository: get owner: %w", err)
	}

	return ownerID, nil
}

func (r *repository) DeleteFile(ctx context.Context, id string) error {
	if _, err := postgres.Exec(ctx, r.db, deleteFileQuery, pgx.NamedArgs{"id": id}); err != nil {
		return fmt.Errorf("files repository: delete file: %w", err)
	}

	return nil
}
