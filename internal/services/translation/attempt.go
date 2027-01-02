package translation

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

// attempt is a translation on its way. Everybody who needs the same texts waits for it: the site asks again when it has waited
// for too long, and one more request to the provider would cost as much as the first one.
type attempt struct {
	// done is closed when the other fields are ready.
	done        chan struct{}
	translation entities.Translation
	err         error

	// hasReader belongs to the mutex of the service.
	hasReader bool
}

// attemptKey has the hash of the texts: a changed post needs another translation.
type attemptKey struct {
	postID     string
	sourceHash string
	lang       entities.Lang
	scope      entities.TranslationScope
}

// join returns the attempt that is already on its way or starts a new one. It ends with the service, not with the caller.
func (s *service) join(
	ctx context.Context,
	texts entities.PostTexts,
	lang entities.Lang,
	scope entities.TranslationScope,
	isReader bool,
) *attempt {
	key := attemptKey{postID: texts.ID, sourceHash: sourceHash(texts), lang: lang, scope: scope}

	s.attemptsMutex.Lock()
	defer s.attemptsMutex.Unlock()

	if running, ok := s.attempts[key]; ok {
		running.hasReader = running.hasReader || isReader

		return running
	}

	started := &attempt{done: make(chan struct{}), hasReader: isReader}
	s.attempts[key] = started

	s.start(ctx, func(ctx context.Context) {
		defer s.finish(key, started)

		started.translation, started.err = s.translate(ctx, texts, lang, scope)

		// The provider is not guilty when the service stops.
		if started.err != nil && ctx.Err() == nil && s.hasReader(started) {
			s.save(ctx, newTranslation(texts, lang, scope, entities.TranslationFailed))
		}
	})

	return started
}

// hasReader tells whether a failure has to be remembered. Without a reader nobody has seen it, and the first one may try again.
func (s *service) hasReader(running *attempt) bool {
	s.attemptsMutex.Lock()
	defer s.attemptsMutex.Unlock()

	return running.hasReader
}

func (s *service) finish(key attemptKey, finished *attempt) {
	s.attemptsMutex.Lock()
	delete(s.attempts, key)
	s.attemptsMutex.Unlock()

	close(finished.done)
}
