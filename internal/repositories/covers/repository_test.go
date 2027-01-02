package covers_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/covers"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres/postgrestest"
)

func TestReserve(t *testing.T) {
	// arrange
	db := postgrestest.New(t, postgrestest.Blog)
	repository := covers.New(db)

	_, err := postgres.Exec(t.Context(), db, `INSERT INTO users (id, name, email) VALUES ('ann', 'Ann', 'ann@example.com')`, nil)
	require.NoError(t, err)

	_, err = postgres.Exec(t.Context(), db, `
		INSERT INTO posts (id, title, cover_url, user_id) VALUES ('1', '', 'used', 'ann'), ('2', '', 'used', 'ann'), ('3', '', '', 'ann')`, nil)
	require.NoError(t, err)

	add := func(url, topic string) bool {
		added, err := repository.AddPhoto(t.Context(), entities.ReservedPhoto{URL: url, Topic: topic})
		require.NoError(t, err)

		return added
	}

	// act and assert
	require.False(t, add("used", "ai"), "a post has it")
	require.True(t, add("science-1", "science"))
	require.True(t, add("ai-1", "ai"))
	require.False(t, add("ai-1", "ai"), "the reserve has it")

	used, err := repository.CountUsed(t.Context())
	require.NoError(t, err)
	require.Equal(t, map[string]int{"used": 2}, used)

	reserve, err := repository.CountReserve(t.Context())
	require.NoError(t, err)
	require.Equal(t, map[string]int{"science": 1, "ai": 1}, reserve)

	for _, want := range []string{"ai-1", "science-1"} {
		photo, err := repository.TakePhoto(t.Context(), "ai")
		require.NoError(t, err)
		require.Equal(t, want, photo.URL)
	}

	_, err = repository.TakePhoto(t.Context(), "ai")
	require.ErrorIs(t, err, repositories.ErrNotFound)
}

func TestTakePhotoInParallel(t *testing.T) {
	// arrange
	const photos = 8

	repository := covers.New(postgrestest.New(t, postgrestest.Blog))

	for number := range photos {
		_, err := repository.AddPhoto(t.Context(), entities.ReservedPhoto{URL: fmt.Sprint(number), Topic: "ai"})
		require.NoError(t, err)
	}

	// act
	var (
		group sync.WaitGroup
		taken sync.Map
	)

	for range photos {
		group.Go(func() {
			photo, err := repository.TakePhoto(t.Context(), "ai")
			if err != nil {
				t.Error(err)
			}

			if _, repeated := taken.LoadOrStore(photo.URL, true); repeated {
				t.Errorf("two posts got the photo %s", photo.URL)
			}
		})
	}

	group.Wait()
}
