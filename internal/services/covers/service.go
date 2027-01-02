// Package covers finds a picture for a post that came without one.
package covers

import (
	"cmp"
	"context"
	"errors"
	"slices"

	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/unsplash"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	coversrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/covers"
)

const (
	// reserveSize is enough for about ten days: the news bot publishes two posts a day without a picture.
	reserveSize = 20
	// maxRequestsPerRefill protects the hourly quota of Unsplash.
	maxRequestsPerRefill = 3
	// fewCovers is when the owner should add pictures to pool.json or set the key of Unsplash.
	fewCovers = 20
	// maxWaitingReports limits the memory while Unsplash does not answer.
	maxWaitingReports = 100
)

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service chooses pictures.
type Service interface {
	// PickCover returns a picture that no post has. It repeats the least used one only when all are taken.
	// It never waits for Unsplash: photos come from the reserve in the database.
	PickCover(ctx context.Context, tags []string, title string) (entities.Cover, error)
	// RefillReserve gets new photos from Unsplash when the reserve is not full.
	RefillReserve(ctx context.Context) error
	// ReportDownloads tells Unsplash about photos that posts took. It works until the context ends.
	ReportDownloads(ctx context.Context) error
}

type service struct {
	repository coversrepo.Repository
	client     unsplash.Client
	pool       pool
	logger     *zap.Logger
	downloads  chan string
}

// New creates the service. Without a client it uses what is already in the reserve and does not refill it.
func New(repository coversrepo.Repository, client unsplash.Client, logger *zap.Logger) (Service, error) {
	stock, err := loadPool()
	if err != nil {
		return nil, err
	}

	return &service{
		repository: repository,
		client:     client,
		pool:       stock,
		logger:     logger,
		downloads:  make(chan string, maxWaitingReports),
	}, nil
}

func (s *service) PickCover(ctx context.Context, tags []string, title string) (entities.Cover, error) {
	subject := s.pool.findTopic(tags)

	photo, err := s.repository.TakePhoto(ctx, subject.Name)
	if err == nil {
		s.queueReport(photo.DownloadLocation)

		return entities.Cover{URL: photo.URL, CreditName: &photo.CreditName, CreditURL: &photo.CreditURL}, nil
	}

	if !errors.Is(err, repositories.ErrNotFound) {
		return entities.Cover{}, err
	}

	used, err := s.repository.CountUsed(ctx)
	if err != nil {
		return entities.Cover{}, err
	}

	return entities.Cover{URL: s.pickFromPool(subject, used, title)}, nil
}

// pickFromPool prefers the topic, but a new picture about something else is better than a repeated one.
func (s *service) pickFromPool(subject topic, used map[string]int, title string) string {
	stock, bundled := onlyFree(s.pool.stock, used), onlyFree(s.pool.Bundled, used)

	if left := len(stock) + len(bundled); left <= fewCovers {
		s.logger.Warn("Free covers are running out, add photos to pool.json or set UNSPLASH_ACCESS_KEY", zap.Int("left", left))
	}

	return cmp.Or(
		pick(onlyFree(subject.Covers, used), title),
		pick(stock, title),
		pick(bundled, title),
		pick(s.leastUsed(used), title),
	)
}

func (s *service) leastUsed(used map[string]int) []string {
	all := slices.Concat(s.pool.stock, s.pool.Bundled)

	fewest := used[all[0]]
	for _, cover := range all {
		fewest = min(fewest, used[cover])
	}

	return slices.DeleteFunc(all, func(cover string) bool { return used[cover] != fewest })
}

func (s *service) RefillReserve(ctx context.Context) error {
	photos, err := s.repository.CountReserve(ctx)
	if err != nil {
		return err
	}

	size := 0
	for _, count := range photos {
		size += count
	}

	for request := 0; request < maxRequestsPerRefill && size < reserveSize; request++ {
		subject := slices.MinFunc(s.pool.Topics, func(left, right topic) int {
			return cmp.Compare(photos[left.Name], photos[right.Name])
		})

		added, err := s.addPhotos(ctx, subject, reserveSize-size)
		if err != nil {
			return err
		}

		size += added
		photos[subject.Name] += added
	}

	return nil
}

func (s *service) addPhotos(ctx context.Context, subject topic, limit int) (int, error) {
	found, err := s.client.GetRandomPhotos(ctx, subject.Search)
	if err != nil {
		return 0, err
	}

	added := 0

	for _, photo := range found {
		if added == limit {
			break
		}

		isNew, err := s.repository.AddPhoto(ctx, entities.ReservedPhoto{
			URL:              photo.URL,
			Topic:            subject.Name,
			CreditName:       photo.CreditName,
			CreditURL:        photo.CreditURL,
			DownloadLocation: photo.DownloadLocation,
		})
		if err != nil {
			return added, err
		}

		if isNew {
			added++
		}
	}

	return added, nil
}

func (s *service) queueReport(location *string) {
	if s.client == nil || location == nil {
		return
	}

	select {
	case s.downloads <- *location:
	default:
		s.logger.Warn("Too many unsent reports for Unsplash, one is dropped")
	}
}

func (s *service) ReportDownloads(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case location := <-s.downloads:
			if err := s.client.ReportDownload(ctx, location); err != nil {
				s.logger.Warn("Cannot report a used photo", zap.Error(err))
			}
		}
	}
}

func onlyFree(covers []string, used map[string]int) []string {
	return slices.DeleteFunc(slices.Clone(covers), func(cover string) bool { return used[cover] > 0 })
}
