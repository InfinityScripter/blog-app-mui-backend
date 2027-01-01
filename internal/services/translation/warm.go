package translation

import (
	"context"

	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

// warmOutcome is what happened to one post.
type warmOutcome string

const (
	outcomeTranslated warmOutcome = "translated"
	outcomeCached     warmOutcome = "cached"
	outcomeFailed     warmOutcome = "failed"
)

func (s *service) WarmPost(ctx context.Context, post entities.Post) {
	s.start(ctx, func(ctx context.Context) {
		for _, lang := range entities.TranslatedLangs() {
			s.warm(ctx, textsOf(post), lang, entities.TranslationFull)
		}
	})
}

func (s *service) WarmAll(ctx context.Context, langs []entities.Lang, scope entities.TranslationScope) bool {
	if !s.isWarming.CompareAndSwap(false, true) {
		return false
	}

	s.start(ctx, func(ctx context.Context) {
		defer s.isWarming.Store(false)

		posts, err := s.repository.GetPublishedPosts(ctx)
		if err != nil {
			s.logger.Error("Cannot start the translation of all posts", zap.Error(err))

			return
		}

		for _, lang := range langs {
			s.warmPosts(ctx, posts, lang, scope)
		}
	})

	return true
}

func (s *service) warmPosts(ctx context.Context, posts []entities.PostTexts, lang entities.Lang, scope entities.TranslationScope) {
	outcomes := map[warmOutcome]int{}

	for _, post := range posts {
		if ctx.Err() != nil {
			break
		}

		outcomes[s.warm(ctx, post, lang, scope)]++
	}

	s.logger.Info("Posts are translated",
		zap.String("lang", string(lang)),
		zap.String("scope", string(scope)),
		zap.Int("posts", len(posts)),
		zap.Int("translated", outcomes[outcomeTranslated]),
		zap.Int("cached", outcomes[outcomeCached]),
		zap.Int("failed", outcomes[outcomeFailed]),
	)
}

// warm does not save a failure: no reader has waited for it, so the first one may try again.
func (s *service) warm(ctx context.Context, texts entities.PostTexts, lang entities.Lang, scope entities.TranslationScope) warmOutcome {
	stored, err := s.getTranslation(ctx, texts.ID, lang)
	if err != nil {
		s.logger.Error("Cannot read a translation", zap.String("post_id", texts.ID), zap.Error(err))

		return outcomeFailed
	}

	if isReady(stored, texts, scope) {
		return outcomeCached
	}

	if _, err = s.translate(ctx, texts, lang, scope); err != nil {
		return outcomeFailed
	}

	return outcomeTranslated
}
