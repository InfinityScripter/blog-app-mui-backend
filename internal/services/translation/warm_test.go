package translation

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

func TestWarmPost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFixture(t)
		f.store()
		f.answer(time.Second).Times(3)

		start := time.Now()

		f.service.WarmPost(t.Context(), newPost("a"))
		require.Zero(t, time.Since(start), "the author must not wait")

		time.Sleep(time.Minute)
		synctest.Wait()
		require.Len(t, f.saved, 1)
		require.Equal(t, entities.TranslationFull, f.saved[0].Scope)
	})
}

func TestReaderJoinsTheWarmUp(t *testing.T) {
	cases := []struct {
		name    string
		prepare func(f *fixture)
		title   string
		saved   entities.TranslationStatus
	}{
		{
			name:    "and gets its translation",
			prepare: func(f *fixture) { f.answer(time.Second).Times(3) },
			title:   "[EN] Заголовок a",
			saved:   entities.TranslationOK,
		},
		{
			name:    "and its failure is remembered: the next readers do not ask the provider",
			prepare: func(f *fixture) { f.answer(24 * time.Hour) },
			title:   "Заголовок a",
			saved:   entities.TranslationFailed,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := newFixture(t)
				f.store()
				tc.prepare(f)
				f.service.WarmPost(t.Context(), newPost("a"))
				synctest.Wait()

				got := f.service.TranslatePost(t.Context(), newPost("a"), entities.LangEN)

				time.Sleep(translationTimeout)
				synctest.Wait()
				require.Equal(t, tc.title, got.Title)
				require.Len(t, f.saved, 1)
				require.Equal(t, tc.saved, f.saved[0].Status)
			})
		})
	}
}

func TestWarmAll(t *testing.T) {
	full, summary, refused, unknown := newPost("full"), newPost("summary"), newPost("refused"), newPost("unknown")

	cases := []struct {
		name  string
		scope entities.TranslationScope
		calls int
		want  []string
	}{
		{name: "summary", scope: entities.TranslationSummary, calls: 2 * 2, want: []string{"refused", "unknown"}},
		{name: "full", scope: entities.TranslationFull, calls: 3 * 3, want: []string{"summary", "refused", "unknown"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := newFixture(t)
				// arrange: an explicit run repeats even a recent failure
				f.store(
					stored(full, entities.TranslationFull),
					stored(summary, entities.TranslationSummary),
					failed(refused, time.Minute),
				)
				f.repository.EXPECT().GetPublishedPosts(gomock.Any()).
					Return([]entities.PostTexts{textsOf(full), textsOf(summary), textsOf(refused), textsOf(unknown)}, nil)
				f.answer(0).Times(tc.calls)

				// act
				started := f.service.WarmAll(t.Context(), entities.TranslatedLangs(), tc.scope)

				synctest.Wait()

				// assert
				require.True(t, started)

				saved := []string{}
				for _, translation := range f.saved {
					require.Equal(t, entities.TranslationOK, translation.Status)
					require.Equal(t, tc.scope, translation.Scope)

					saved = append(saved, translation.PostID)
				}

				require.Equal(t, tc.want, saved)
			})
		})
	}
}

func TestWarmAllGoesOnAfterFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFixture(t)
		f.store()
		f.repository.EXPECT().GetPublishedPosts(gomock.Any()).
			Return([]entities.PostTexts{textsOf(newPost("a")), textsOf(newPost("b"))}, nil)
		gomock.InOrder(f.refuse(), f.answer(0).Times(2))

		f.service.WarmAll(t.Context(), entities.TranslatedLangs(), entities.TranslationSummary)
		synctest.Wait()

		require.Len(t, f.saved, 1)
		require.Equal(t, "b", f.saved[0].PostID)
	})
}

func TestWarmAllRunsOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFixture(t)
		// arrange
		warm := func() bool {
			return f.service.WarmAll(t.Context(), entities.TranslatedLangs(), entities.TranslationSummary)
		}

		f.store()
		f.repository.EXPECT().GetPublishedPosts(gomock.Any()).Return([]entities.PostTexts{textsOf(newPost("a"))}, nil)
		f.repository.EXPECT().GetPublishedPosts(gomock.Any()).Return(nil, errors.New("database is down")).Times(2)
		f.answer(time.Second).Times(2)

		// act, assert: the second run waits for the end of the first one, a failed run does not block the next
		require.True(t, warm())
		require.False(t, warm())

		for range 2 {
			time.Sleep(time.Minute)
			synctest.Wait()
			require.True(t, warm())
		}

		synctest.Wait()
	})
}

func TestCancelEndsWarmAll(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFixture(t)
		f.store()
		f.repository.EXPECT().GetPublishedPosts(gomock.Any()).
			Return([]entities.PostTexts{textsOf(newPost("a")), textsOf(newPost("b"))}, nil)
		f.answer(time.Hour)

		start := time.Now()

		f.service.WarmAll(t.Context(), entities.TranslatedLangs(), entities.TranslationFull)
		synctest.Wait()
		f.service.Cancel()
		f.service.Wait()

		require.Zero(t, time.Since(start))
		require.Empty(t, f.saved)
	})
}

func TestWaitNeedsTheEndOfWork(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFixture(t)
		// arrange: the provider needs one more second after the cancellation
		f.store()
		f.translator.EXPECT().Translate(gomock.Any(), gomock.Any(), entities.LangEN).
			DoAndReturn(func(ctx context.Context, _ string, _ entities.Lang) (string, error) {
				<-ctx.Done()
				time.Sleep(time.Second)

				return "", ctx.Err()
			})

		start := time.Now()

		f.service.WarmPost(t.Context(), newPost("a"))
		synctest.Wait()

		// act
		f.service.Cancel()
		f.service.Wait()

		// assert
		require.Equal(t, time.Second, time.Since(start))
	})
}
