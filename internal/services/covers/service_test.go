package covers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/unsplash"
	clientmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/clients/unsplash/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/covers/mocks"
)

func newService(t *testing.T, client unsplash.Client) (*service, *mocks.MockRepository) {
	t.Helper()

	repository := mocks.NewMockRepository(gomock.NewController(t))

	created, err := New(repository, client, zap.NewNop())
	require.NoError(t, err)

	return created.(*service), repository
}

func taken(covers ...[]string) map[string]int {
	used := make(map[string]int)

	for _, list := range covers {
		for _, cover := range list {
			used[cover]++
		}
	}

	return used
}

func TestPickCoverFromPool(t *testing.T) {
	stock, err := loadPool()
	require.NoError(t, err)

	ai, all := stock.Topics[0].Covers, append(append([]string{}, stock.stock...), stock.Bundled...)

	for name, test := range map[string]struct {
		tags []string
		used map[string]int
		from []string
	}{
		"the topic of the first known tag": {tags: []string{"новости", " AI ", "безопасность"}, from: ai},
		"another topic when its own is over": {
			tags: []string{"ai"}, used: taken(ai), from: stock.stock,
		},
		"bundled pictures when the stock is over": {tags: []string{"ai"}, used: taken(stock.stock), from: stock.Bundled},
		"the least used one when all are taken":   {used: taken(all, all[1:]), from: all[:1]},
	} {
		t.Run(name, func(t *testing.T) {
			service, repository := newService(t, nil)
			repository.EXPECT().TakePhoto(gomock.Any(), gomock.Any()).Return(entities.ReservedPhoto{}, repositories.ErrNotFound)
			repository.EXPECT().CountUsed(gomock.Any()).Return(test.used, nil)

			cover, err := service.PickCover(t.Context(), test.tags, "Заголовок")

			require.NoError(t, err)
			require.Contains(t, test.from, cover.URL)
			require.Nil(t, cover.CreditName)

			if name != "the least used one when all are taken" {
				require.Zero(t, test.used[cover.URL])
			}
		})
	}
}

func TestPickCoverReportsPhotoFromReserve(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// arrange
		client := clientmocks.NewMockClient(gomock.NewController(t))
		service, repository := newService(t, client)
		ctx, stop := context.WithCancel(t.Context())

		repository.EXPECT().TakePhoto(gomock.Any(), "ai").Return(entities.ReservedPhoto{
			URL: "https://photo", CreditName: "Ann", CreditURL: "https://ann", DownloadLocation: new("https://download"),
		}, nil).Times(2)

		reported := 0

		client.EXPECT().ReportDownload(gomock.Any(), "https://download").DoAndReturn(func(context.Context, string) error {
			reported++

			return errors.New("unsplash is down")
		}).Times(2)

		go func() { _ = service.ReportDownloads(ctx) }()

		// act
		for range 2 {
			cover, err := service.PickCover(ctx, []string{"ai"}, "Title")
			require.NoError(t, err)
			require.Equal(t, entities.Cover{URL: "https://photo", CreditName: new("Ann"), CreditURL: new("https://ann")}, cover)
		}

		// assert: one failed report does not stop the next one
		synctest.Wait()
		require.Equal(t, 2, reported)
		stop()
	})
}

func TestRefillReserve(t *testing.T) {
	photos := func(prefix string, count int) []unsplash.Photo {
		list := make([]unsplash.Photo, count)
		for index := range list {
			list[index].URL = fmt.Sprintf("%s-%d", prefix, index)
		}

		return list
	}

	t.Run("a full reserve needs no requests", func(t *testing.T) {
		service, repository := newService(t, clientmocks.NewMockClient(gomock.NewController(t)))
		repository.EXPECT().CountReserve(gomock.Any()).Return(map[string]int{"ai": 20}, nil)

		require.NoError(t, service.RefillReserve(t.Context()))
	})

	t.Run("takes topics with the fewest photos and skips known photos", func(t *testing.T) {
		client := clientmocks.NewMockClient(gomock.NewController(t))
		service, repository := newService(t, client)
		saved := map[string]int{}

		repository.EXPECT().CountReserve(gomock.Any()).Return(map[string]int{"ai": 3}, nil)
		gomock.InOrder(
			client.EXPECT().GetRandomPhotos(gomock.Any(), "cyber security").Return(photos("new", 10), nil),
			client.EXPECT().GetRandomPhotos(gomock.Any(), "software development code").Return(photos("known", 10), nil),
			client.EXPECT().GetRandomPhotos(gomock.Any(), "software development code").Return(photos("new", 10), nil),
		)
		repository.EXPECT().AddPhoto(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, photo entities.ReservedPhoto) (bool, error) {
				isNew := strings.HasPrefix(photo.URL, "new")
				if isNew {
					saved[photo.Topic]++
				}

				return isNew, nil
			}).AnyTimes()

		require.NoError(t, service.RefillReserve(t.Context()))
		require.Equal(t, map[string]int{"security": 10, "dev": 7}, saved)
	})

	t.Run("a failed request ends the run", func(t *testing.T) {
		client := clientmocks.NewMockClient(gomock.NewController(t))
		service, repository := newService(t, client)
		down := errors.New("limit is reached")

		repository.EXPECT().CountReserve(gomock.Any()).Return(map[string]int{}, nil)
		client.EXPECT().GetRandomPhotos(gomock.Any(), gomock.Any()).Return(nil, down)

		require.ErrorIs(t, service.RefillReserve(t.Context()), down)
	})
}
