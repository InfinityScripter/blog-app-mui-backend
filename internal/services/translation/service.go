// Package translation shows posts in other languages and keeps the translations in the database.
package translation

import (
	"context"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/translator"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	translationsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/translations"
)

const (
	// listBudget is how long one list waits for the provider. The list itself matters more than its translation,
	// and the site gives up on a request after ten seconds.
	listBudget = 3 * time.Second
	// postBudget is shorter than the write timeout of the server, so a reader of a long article gets at least the original.
	postBudget = time.Minute
	// translationTimeout is for one post with all its chunks and repeated requests.
	translationTimeout = 10 * time.Minute
	// retryCooldown is how long readers do not ask for a post that the provider has refused.
	// Without it every view of a list repeats all failed requests, and the provider blocks the key.
	retryCooldown = 6 * time.Hour
)

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service translates posts. Reading never fails because of a translation: the reader gets the original text instead.
type Service interface {
	// TranslateSummaries replaces titles and descriptions of a list. The content stays in the original language.
	// Posts must have their content: it shows whether a stored translation is still valid.
	TranslateSummaries(ctx context.Context, posts []entities.Post, lang entities.Lang) []entities.Post
	// TranslatePost replaces the title, the description and the content.
	TranslatePost(ctx context.Context, post entities.Post, lang entities.Lang) entities.Post
	// WarmPost translates a new post in the background, so that the first reader does not wait.
	WarmPost(ctx context.Context, post entities.Post)
	// WarmAll translates all published posts in the background, including those that the provider has refused before.
	// It returns false when the previous run is not over.
	WarmAll(ctx context.Context, langs []entities.Lang, scope entities.TranslationScope) bool
	// Cancel ends all translations, and the readers who wait for them get the original text.
	// Call it once, when the shutdown begins.
	Cancel()
	// Wait returns when the work in the background is over. Call it after Cancel, when no new requests can come.
	Wait()
}

type service struct {
	repository translationsrepo.Repository
	translator translator.Translator
	logger     *zap.Logger

	background sync.WaitGroup
	stopping   chan struct{}
	isWarming  atomic.Bool
}

// New creates the service.
func New(repository translationsrepo.Repository, translator translator.Translator, logger *zap.Logger) Service {
	return &service{repository: repository, translator: translator, logger: logger, stopping: make(chan struct{})}
}

func (s *service) TranslateSummaries(ctx context.Context, posts []entities.Post, lang entities.Lang) []entities.Post {
	if lang == entities.LangRU || len(posts) == 0 {
		return posts
	}

	ids := make([]string, 0, len(posts))
	for _, post := range posts {
		ids = append(ids, post.ID)
	}

	stored, err := s.repository.GetSummaries(ctx, ids, lang)
	if err != nil {
		s.logger.Error("Cannot read translations, the list stays in the original language", zap.Error(err))

		return posts
	}

	ctx, cancel := context.WithTimeout(ctx, listBudget)
	defer cancel()

	result := slices.Clone(posts)

	for i, post := range posts {
		texts := textsOf(post)
		translation := stored[post.ID]

		if !isReady(translation, texts, entities.TranslationSummary) {
			if isCoolingDown(translation, texts) || ctx.Err() != nil {
				continue
			}

			var ok bool
			if translation, ok = s.translateForReader(ctx, texts, lang, entities.TranslationSummary); !ok {
				continue
			}
		}

		result[i] = withSummary(post, translation)
	}

	return result
}

func (s *service) TranslatePost(ctx context.Context, post entities.Post, lang entities.Lang) entities.Post {
	if lang == entities.LangRU {
		return post
	}

	stored, err := s.getTranslation(ctx, post.ID, lang)
	if err != nil {
		s.logger.Error("Cannot read a translation, the post stays in the original language", zap.Error(err))

		return post
	}

	texts := textsOf(post)

	if isReady(stored, texts, entities.TranslationFull) {
		return withTexts(post, stored)
	}

	if isCoolingDown(stored, texts) {
		return post
	}

	ctx, cancel := context.WithTimeout(ctx, postBudget)
	defer cancel()

	if translation, ok := s.translateForReader(ctx, texts, lang, entities.TranslationFull); ok {
		return withTexts(post, translation)
	}

	if isReady(stored, texts, entities.TranslationSummary) {
		return withSummary(post, stored)
	}

	return post
}

// translateForReader returns false when the provider refuses or the context of the reader ends.
// The translation goes on without the reader, and the next one finds it in the database.
func (s *service) translateForReader(
	ctx context.Context,
	texts entities.PostTexts,
	lang entities.Lang,
	scope entities.TranslationScope,
) (entities.Translation, bool) {
	done := make(chan entities.Translation, 1)

	s.start(ctx, func(ctx context.Context) {
		defer close(done)

		translation, err := s.translate(ctx, texts, lang, scope)
		if err == nil {
			done <- translation

			return
		}

		// The provider is not guilty when the service stops.
		if ctx.Err() == nil {
			s.save(ctx, newTranslation(texts, lang, scope, entities.TranslationFailed))
		}
	})

	select {
	case translation, ok := <-done:
		return translation, ok
	case <-ctx.Done():
		return entities.Translation{}, false
	}
}

// translate asks the provider and saves the answer.
func (s *service) translate(
	ctx context.Context,
	texts entities.PostTexts,
	lang entities.Lang,
	scope entities.TranslationScope,
) (entities.Translation, error) {
	translation := newTranslation(texts, lang, scope, entities.TranslationOK)

	if err := s.askProvider(ctx, &translation); err != nil {
		s.logger.Warn("Cannot translate a post", zap.String("post_id", texts.ID), zap.String("lang", string(lang)), zap.Error(err))

		return entities.Translation{}, err
	}

	s.save(ctx, translation)

	return translation, nil
}

// askProvider replaces the original texts one by one: parallel requests run into the rate limit.
func (s *service) askProvider(ctx context.Context, translation *entities.Translation) error {
	ctx, cancel := context.WithTimeout(ctx, translationTimeout)
	defer cancel()

	texts := []*string{&translation.Title, &translation.Description}
	if translation.Scope == entities.TranslationFull {
		texts = append(texts, &translation.Content)
	}

	for _, text := range texts {
		translated, err := s.translator.Translate(ctx, *text, translation.Lang)
		if err != nil {
			return err
		}

		*text = translated
	}

	return nil
}

// save does not fail: without the row the next reader asks the provider again.
func (s *service) save(ctx context.Context, translation entities.Translation) {
	if err := s.repository.SaveTranslation(ctx, translation); err != nil {
		s.logger.Error("Cannot save a translation", zap.String("post_id", translation.PostID), zap.Error(err))
	}
}

// getTranslation returns an empty translation when there is none. It does not match any post.
func (s *service) getTranslation(ctx context.Context, postID string, lang entities.Lang) (entities.Translation, error) {
	translation, err := s.repository.GetTranslation(ctx, postID, lang)
	if errors.Is(err, repositories.ErrNotFound) {
		return entities.Translation{}, nil
	}

	return translation, err
}

// start runs work that lives longer than the request and ends with the service.
func (s *service) start(ctx context.Context, work func(ctx context.Context)) {
	ctx, cancel := context.WithCancel(context.WithoutCancel(ctx))

	s.background.Go(func() {
		defer cancel()

		work(ctx)
	})
	s.background.Go(func() {
		select {
		case <-s.stopping:
			cancel()
		case <-ctx.Done():
		}
	})
}

func (s *service) Cancel() {
	close(s.stopping)
}

func (s *service) Wait() {
	s.background.Wait()
}
