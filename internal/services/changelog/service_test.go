package changelog

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/changelog/mocks"
)

func TestCreateReleaseMakesSlug(t *testing.T) {
	cases := []struct {
		name    string
		release entities.ModelRelease
		want    string
	}{
		{
			name:    "from the facts",
			release: entities.ModelRelease{Vendor: "OpenAI", Model: "GPT-5", Version: "2025-06"},
			want:    "openai-gpt-5-2025-06",
		},
		{
			name:    "from the request",
			release: entities.ModelRelease{Vendor: "OpenAI", Model: "GPT-5", Version: "2025-06", Slug: "My Slug!"},
			want:    "my-slug",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repository := mocks.NewMockRepository(gomock.NewController(t))
			repository.EXPECT().CreateRelease(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, release entities.ModelRelease) (entities.ModelRelease, error) {
					return release, nil
				})

			created, err := New(repository).CreateRelease(t.Context(), tc.release)

			require.NoError(t, err)
			require.Equal(t, tc.want, created.Slug)
			require.NotEmpty(t, created.ID)
			require.NotNil(t, created.Changes)
		})
	}
}

func TestCreateReleaseRefusesEmptySlug(t *testing.T) {
	service := New(mocks.NewMockRepository(gomock.NewController(t)))

	_, err := service.CreateRelease(t.Context(), entities.ModelRelease{Vendor: "Яндекс", Model: "Алиса", Version: "Про"})

	require.Equal(t, apperr.BadRequest("slug: must have Latin letters or digits"), err)
}

func TestFindMissing(t *testing.T) {
	repository := mocks.NewMockRepository(gomock.NewController(t))
	repository.EXPECT().GetSlugs(gomock.Any()).Return([]string{"openai-gpt-5-2025-06", "other"}, nil)

	known := entities.ModelRelease{Vendor: "OpenAI", Model: "GPT-5", Version: "2025-06"}
	unknown := entities.ModelRelease{Vendor: "OpenAI", Model: "GPT-5", Version: "2025-07"}

	missing, err := New(repository).FindMissing(t.Context(), []entities.ModelRelease{known, unknown})

	require.NoError(t, err)
	require.Equal(t, []entities.ModelRelease{unknown}, missing)
}
