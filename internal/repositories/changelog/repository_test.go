package changelog

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres/postgrestest"
)

func TestPricesKeepTheirValue(t *testing.T) {
	repository := New(postgrestest.New(t, postgrestest.Blog))

	for _, price := range []float64{0, 0.15, 0.0000001, 2.19, 0.1 + 0.2, 1e21, -1.5} {
		release := entities.ModelRelease{
			ID:         uuid.NewString(),
			Slug:       uuid.NewString(),
			ReleasedAt: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
			PriceIn:    &price,
			Changes:    []string{},
		}

		_, err := repository.CreateRelease(t.Context(), release)
		require.NoError(t, err)

		stored, err := repository.GetReleaseBySlug(t.Context(), release.Slug)
		require.NoError(t, err)
		require.Equal(t, price, *stored.PriceIn)
		require.Nil(t, stored.PriceOut)
	}
}
