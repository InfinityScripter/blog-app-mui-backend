package translation

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	translatormocks "github.com/InfinityScripter/blog-app-mui-backend/internal/clients/translator/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	repositorymocks "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/translations/mocks"
)

var errProvider = errors.New("provider refused")

type fixture struct {
	repository *repositorymocks.MockRepository
	translator *translatormocks.MockTranslator
	service    Service
	// saved collects what the service wrote. Two translations may end at the same time.
	saved      []entities.Translation
	savedMutex sync.Mutex
}

// newFixture needs the test of a bubble, where time is not real.
func newFixture(t *testing.T) *fixture {
	t.Helper()

	controller := gomock.NewController(t)
	f := &fixture{
		repository: repositorymocks.NewMockRepository(controller),
		translator: translatormocks.NewMockTranslator(controller),
	}
	f.service = New(f.repository, f.translator, zap.NewNop())

	f.repository.EXPECT().SaveTranslation(gomock.Any(), gomock.Any()).AnyTimes().
		DoAndReturn(func(ctx context.Context, translation entities.Translation) error {
			f.savedMutex.Lock()
			defer f.savedMutex.Unlock()

			f.saved = append(f.saved, translation)

			return ctx.Err()
		})

	return f
}

// answer makes the provider work with the pause before every text.
func (f *fixture) answer(pause time.Duration) *gomock.Call {
	return f.translator.EXPECT().Translate(gomock.Any(), gomock.Any(), entities.LangEN).
		DoAndReturn(func(ctx context.Context, text string, _ entities.Lang) (string, error) {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(pause):
				return "[EN] " + text, nil
			}
		})
}

func (f *fixture) refuse() *gomock.Call {
	return f.translator.EXPECT().Translate(gomock.Any(), gomock.Any(), entities.LangEN).Return("", errProvider)
}

func (f *fixture) store(translations ...entities.Translation) {
	rows := map[string]entities.Translation{}
	for _, translation := range translations {
		rows[translation.PostID] = translation
	}

	f.repository.EXPECT().GetSummaries(gomock.Any(), gomock.Any(), entities.LangEN).Return(rows, nil).AnyTimes()
	f.repository.EXPECT().GetTranslation(gomock.Any(), gomock.Any(), entities.LangEN).AnyTimes().
		DoAndReturn(func(_ context.Context, postID string, _ entities.Lang) (entities.Translation, error) {
			if row, ok := rows[postID]; ok {
				return row, nil
			}

			return entities.Translation{}, repositories.ErrNotFound
		})
}

func newPost(id string) entities.Post {
	return entities.Post{ID: id, Title: "Заголовок " + id, Description: "Описание", Content: "<p>Тело</p>", TotalViews: 7}
}

func stored(post entities.Post, scope entities.TranslationScope) entities.Translation {
	translation := newTranslation(textsOf(post), entities.LangEN, scope, entities.TranslationOK)
	translation.Title, translation.Description = "Title "+post.ID, "Description"

	if scope == entities.TranslationFull {
		translation.Content = "<p>Body</p>"
	}

	return translation
}

func failed(post entities.Post, age time.Duration) entities.Translation {
	translation := newTranslation(textsOf(post), entities.LangEN, entities.TranslationFull, entities.TranslationFailed)
	translation.UpdatedAt = time.Now().Add(-age)

	return translation
}

func titles(posts []entities.Post) []string {
	result := make([]string, 0, len(posts))
	for _, post := range posts {
		result = append(result, post.Title)
	}

	return result
}

func TestSourceHashFitsStoredRows(t *testing.T) {
	// printf '%s' 'Заголовок Описание <p>Тело</p>' | sha256sum
	const want = "d2319a4b3f90aedd722b42e4b62483300282755e177aeccd799ed17bfcc63306"

	require.Equal(t, want, sourceHash(entities.PostTexts{Title: "Заголовок", Description: "Описание", Content: "<p>Тело</p>"}))
}

func TestOriginalLanguageNeedsNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFixture(t)
		post := newPost("a")

		require.Equal(t, post, f.service.TranslatePost(t.Context(), post, entities.LangRU))
		require.Equal(t, []entities.Post{post}, f.service.TranslateSummaries(t.Context(), []entities.Post{post}, entities.LangRU))
	})
}

func TestTranslatePost(t *testing.T) {
	post := newPost("a")

	changed := newPost("a")
	changed.Content = "<p>Новое</p>"

	untouched := func(post entities.Post, title, description, content string) entities.Post {
		post.Title, post.Description, post.Content = title, description, content

		return post
	}
	translated := untouched(post, "[EN] Заголовок a", "[EN] Описание", "[EN] <p>Тело</p>")

	cases := []struct {
		name    string
		prepare func(f *fixture)
		post    entities.Post
		want    entities.Post
		saved   []entities.TranslationStatus
	}{
		{
			name:    "a full translation comes from the database",
			prepare: func(f *fixture) { f.store(stored(post, entities.TranslationFull)) },
			post:    post,
			want:    untouched(post, "Title a", "Description", "<p>Body</p>"),
		},
		{
			name:    "a new post is translated",
			prepare: func(f *fixture) { f.store(); f.answer(0).Times(3) },
			post:    post,
			want:    translated,
			saved:   []entities.TranslationStatus{entities.TranslationOK},
		},
		{
			name:    "a summary has no content, so all texts are translated",
			prepare: func(f *fixture) { f.store(stored(post, entities.TranslationSummary)); f.answer(0).Times(3) },
			post:    post,
			want:    translated,
			saved:   []entities.TranslationStatus{entities.TranslationOK},
		},
		{
			name:    "a changed post is translated again",
			prepare: func(f *fixture) { f.store(stored(post, entities.TranslationFull)); f.answer(0).Times(3) },
			post:    changed,
			want:    untouched(changed, "[EN] Заголовок a", "[EN] Описание", "[EN] <p>Новое</p>"),
			saved:   []entities.TranslationStatus{entities.TranslationOK},
		},
		{
			name:    "a failure shows the original",
			prepare: func(f *fixture) { f.store(); f.refuse() },
			post:    post,
			want:    post,
			saved:   []entities.TranslationStatus{entities.TranslationFailed},
		},
		{
			name:    "a failure keeps the translated summary",
			prepare: func(f *fixture) { f.store(stored(post, entities.TranslationSummary)); f.refuse() },
			post:    post,
			want:    untouched(post, "Title a", "Description", "<p>Тело</p>"),
			saved:   []entities.TranslationStatus{entities.TranslationFailed},
		},
		{
			name:    "a recent failure is not repeated",
			prepare: func(f *fixture) { f.store(failed(post, 5*time.Hour)) },
			post:    post,
			want:    post,
		},
		{
			name:    "an old failure is repeated",
			prepare: func(f *fixture) { f.store(failed(post, 7*time.Hour)); f.answer(0).Times(3) },
			post:    post,
			want:    translated,
			saved:   []entities.TranslationStatus{entities.TranslationOK},
		},
		{
			name:    "a failure does not belong to a changed post",
			prepare: func(f *fixture) { f.store(failed(newPost("a"), time.Hour)); f.answer(0).Times(3) },
			post:    changed,
			want:    untouched(changed, "[EN] Заголовок a", "[EN] Описание", "[EN] <p>Новое</p>"),
			saved:   []entities.TranslationStatus{entities.TranslationOK},
		},
		{
			name: "a broken database shows the original",
			prepare: func(f *fixture) {
				f.repository.EXPECT().GetTranslation(gomock.Any(), "a", entities.LangEN).
					Return(entities.Translation{}, errors.New("database is down"))
			},
			post: post,
			want: post,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := newFixture(t)
				tc.prepare(f)

				got := f.service.TranslatePost(t.Context(), tc.post, entities.LangEN)

				f.service.Cancel()
				f.service.Wait()
				require.Equal(t, tc.want, got)
				require.Len(t, f.saved, len(tc.saved))

				for index, status := range tc.saved {
					require.Equal(t, status, f.saved[index].Status)
					require.Equal(t, entities.TranslationFull, f.saved[index].Scope)
					require.Equal(t, sourceHash(textsOf(tc.post)), f.saved[index].SourceHash)
				}
			})
		})
	}
}

func TestTranslatePostDecodesOnlyPlainTexts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFixture(t)
		post := newPost("a")
		row := stored(post, entities.TranslationFull)
		row.Title = "&quot;Title&quot; it&#x27;s&nbsp;&amp; more"
		row.Description = "/list?a=1&region=eu&copy=2"
		row.Content = "<p>Body &amp; tags</p>"
		f.store(row)

		got := f.service.TranslatePost(t.Context(), post, entities.LangEN)

		require.Equal(t, `"Title" it's & more`, got.Title)
		require.Equal(t, "/list?a=1&region=eu&copy=2", got.Description)
		require.Equal(t, "<p>Body &amp; tags</p>", got.Content)
	})
}

func TestTranslatePostDoesNotWaitForever(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFixture(t)
		post, start := newPost("a"), time.Now()

		f.store()
		f.answer(40 * time.Second).Times(3)

		got := f.service.TranslatePost(t.Context(), post, entities.LangEN)

		require.Equal(t, post, got)
		require.Equal(t, postBudget, time.Since(start))

		// The translation goes on and is ready for the next reader.
		time.Sleep(time.Minute)
		synctest.Wait()
		require.Len(t, f.saved, 1)
		require.Equal(t, entities.TranslationOK, f.saved[0].Status)
	})
}

func TestTranslatePostSurvivesTheReader(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFixture(t)
		f.store()
		f.answer(time.Second).Times(3)

		ctx, cancel := context.WithTimeout(t.Context(), time.Second/2)
		defer cancel()

		f.service.TranslatePost(ctx, newPost("a"), entities.LangEN)
		time.Sleep(time.Minute)
		synctest.Wait()

		require.Len(t, f.saved, 1)
		require.Equal(t, entities.TranslationOK, f.saved[0].Status)
	})
}

func TestReadersOfOnePostShareTheTranslation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFixture(t)
		// arrange: the provider needs longer than the first reader waits
		post := newPost("a")

		f.store()
		f.answer(30 * time.Second).Times(3)

		// act
		first := f.service.TranslatePost(t.Context(), post, entities.LangEN)
		second := f.service.TranslatePost(t.Context(), post, entities.LangEN)

		// assert
		require.Equal(t, post, first)
		require.Equal(t, "[EN] Заголовок a", second.Title)
		require.Len(t, f.saved, 1)
	})
}

func TestChangedPostNeedsAnotherTranslation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFixture(t)
		// arrange: the author corrects the title while the old one is being translated
		changed := newPost("a")
		changed.Title = "Без опечатки"

		f.store()
		f.answer(time.Second).Times(2 * 3)
		f.service.WarmPost(t.Context(), newPost("a"))
		synctest.Wait()

		// act
		got := f.service.TranslatePost(t.Context(), changed, entities.LangEN)

		// assert
		require.Equal(t, "[EN] Без опечатки", got.Title)
	})
}

func TestSilentProviderIsAFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFixture(t)
		f.store()
		f.answer(24 * time.Hour)

		f.service.TranslatePost(t.Context(), newPost("a"), entities.LangEN)
		require.Empty(t, f.saved)

		time.Sleep(translationTimeout - postBudget)
		synctest.Wait()
		require.Len(t, f.saved, 1)
		require.Equal(t, entities.TranslationFailed, f.saved[0].Status)
	})
}

func TestCancelReleasesReaders(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFixture(t)
		// arrange: one reader waits for the provider, another one comes for another post during the shutdown
		post, another, start := newPost("a"), newPost("b"), time.Now()

		f.store()
		f.answer(time.Hour).Times(2)

		first := make(chan entities.Post, 1)

		go func() { first <- f.service.TranslatePost(t.Context(), post, entities.LangEN) }()

		synctest.Wait()

		// act
		f.service.Cancel()

		second := f.service.TranslatePost(t.Context(), another, entities.LangEN)

		// assert
		require.Equal(t, post, <-first)
		require.Equal(t, another, second)
		require.Zero(t, time.Since(start))
		require.Empty(t, f.saved, "the provider is not guilty")
	})
}

func TestTranslateSummaries(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFixture(t)
		// arrange
		posts := []entities.Post{newPost("new"), newPost("full"), newPost("summary"), newPost("failed")}
		f.store(
			stored(posts[1], entities.TranslationFull),
			stored(posts[2], entities.TranslationSummary),
			failed(posts[3], time.Hour),
		)
		f.answer(0).Times(2)

		// act
		got := f.service.TranslateSummaries(t.Context(), posts, entities.LangEN)

		// assert
		require.Equal(t, []string{"[EN] Заголовок new", "Title full", "Title summary", "Заголовок failed"}, titles(got))
		require.Equal(t, "Заголовок new", posts[0].Title, "the list of the caller must not change")

		for index, post := range got {
			require.Equal(t, posts[index].Content, post.Content)
		}

		require.Len(t, f.saved, 1)
		require.Equal(t, entities.TranslationSummary, f.saved[0].Scope)
		require.Equal(t, "[EN] Описание", f.saved[0].Description)
		require.Equal(t, "<p>Тело</p>", f.saved[0].Content)
	})
}

func TestTranslateSummariesSavesFailures(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFixture(t)
		f.store()
		f.refuse()

		got := f.service.TranslateSummaries(t.Context(), []entities.Post{newPost("a")}, entities.LangEN)

		require.Equal(t, []string{"Заголовок a"}, titles(got))
		require.Len(t, f.saved, 1)
		require.Equal(t, entities.TranslationFailed, f.saved[0].Status)
	})
}

func TestTranslateSummariesKeepsTheBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFixture(t)
		// arrange: the provider has time for one post of three, the last one is in the database
		start := time.Now()
		posts := []entities.Post{newPost("a"), newPost("b"), newPost("c"), newPost("d")}
		f.store(stored(posts[3], entities.TranslationSummary))
		f.answer(time.Second).Times(4)

		// act
		got := f.service.TranslateSummaries(t.Context(), posts, entities.LangEN)

		// assert
		require.Equal(t, listBudget, time.Since(start))
		require.Equal(t, []string{"[EN] Заголовок a", "Заголовок b", "Заголовок c", "Title d"}, titles(got))

		// The post that was in work is ready for the next reader, the third one was never started.
		time.Sleep(time.Minute)
		synctest.Wait()
		require.Len(t, f.saved, 2)
	})
}

func TestTranslateSummariesWithoutDatabase(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newFixture(t)
		posts := []entities.Post{newPost("a")}

		f.repository.EXPECT().GetSummaries(gomock.Any(), []string{"a"}, entities.LangEN).Return(nil, errors.New("database is down"))

		require.Equal(t, posts, f.service.TranslateSummaries(t.Context(), posts, entities.LangEN))
	})
}
