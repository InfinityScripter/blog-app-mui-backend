// Package covers knows which pictures the posts use and keeps the reserve of photos from Unsplash.
package covers

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

var (
	//go:embed queries/add_photo.sql
	addPhotoQuery string
	//go:embed queries/count_reserve.sql
	countReserveQuery string
	//go:embed queries/count_used.sql
	countUsedQuery string
	//go:embed queries/take_photo.sql
	takePhotoQuery string
)

//go:generate go tool mockgen -source=repository.go -destination=mocks/repository.go -package=mocks

// Repository stores the reserve of photos.
type Repository interface {
	// CountUsed returns how many posts have each picture, drafts too.
	CountUsed(ctx context.Context) (map[string]int, error)
	// CountReserve returns the number of photos per topic.
	CountReserve(ctx context.Context) (map[string]int, error)
	// AddPhoto returns false when the reserve or a post already has the photo.
	AddPhoto(ctx context.Context, photo entities.ReservedPhoto) (bool, error)
	// TakePhoto removes a photo from the reserve, one with the topic if possible.
	// It returns repositories.ErrNotFound when no photo is free.
	TakePhoto(ctx context.Context, topic string) (entities.ReservedPhoto, error)
}

type usedCover struct {
	URL   string `db:"url"`
	Posts int    `db:"posts"`
}

type topicPhotos struct {
	Topic  string `db:"topic"`
	Photos int    `db:"photos"`
}

type repository struct {
	db *postgres.DB
}

// New creates the repository.
func New(db *postgres.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CountUsed(ctx context.Context) (map[string]int, error) {
	rows, err := postgres.Select[usedCover](ctx, r.db, countUsedQuery, nil)
	if err != nil {
		return nil, fmt.Errorf("covers repository: count used: %w", err)
	}

	used := make(map[string]int, len(rows))
	for _, row := range rows {
		used[row.URL] = row.Posts
	}

	return used, nil
}

func (r *repository) CountReserve(ctx context.Context) (map[string]int, error) {
	rows, err := postgres.Select[topicPhotos](ctx, r.db, countReserveQuery, nil)
	if err != nil {
		return nil, fmt.Errorf("covers repository: count reserve: %w", err)
	}

	photos := make(map[string]int, len(rows))
	for _, row := range rows {
		photos[row.Topic] = row.Photos
	}

	return photos, nil
}

func (r *repository) AddPhoto(ctx context.Context, photo entities.ReservedPhoto) (bool, error) {
	added, err := postgres.Exec(ctx, r.db, addPhotoQuery, pgx.NamedArgs{
		"url":               photo.URL,
		"topic":             photo.Topic,
		"credit_name":       photo.CreditName,
		"credit_url":        photo.CreditURL,
		"download_location": photo.DownloadLocation,
	})
	if err != nil {
		return false, fmt.Errorf("covers repository: add photo: %w", err)
	}

	return added > 0, nil
}

func (r *repository) TakePhoto(ctx context.Context, topic string) (entities.ReservedPhoto, error) {
	photo, err := postgres.Get[entities.ReservedPhoto](ctx, r.db, takePhotoQuery, pgx.NamedArgs{"topic": topic})
	if err != nil {
		return photo, fmt.Errorf("covers repository: take photo: %w", err)
	}

	return photo, nil
}
