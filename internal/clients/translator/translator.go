// Package translator translates texts of the site with a remote service.
package translator

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/rest"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

// requestTimeout stops a provider that accepts the connection and then stays silent.
const requestTimeout = time.Minute

var (
	errNoKey       = errors.New("translator: no provider has a key")
	errEmptyAnswer = errors.New("translator: the answer is empty")
	errTruncated   = errors.New("translator: the answer is truncated")
)

//go:generate go tool mockgen -source=translator.go -destination=mocks/translator.go -package=mocks -exclude_interfaces=provider

// Translator translates Russian texts.
type Translator interface {
	// Translate keeps HTML tags. An answer that is empty or cut off is an error, never a result.
	Translate(ctx context.Context, text string, lang entities.Lang) (string, error)
}

// provider is one remote service.
type provider interface {
	// chunkLength is the longest text for one request, in characters.
	chunkLength() int
	translateChunk(ctx context.Context, chunk string, lang entities.Lang) (string, error)
}

type translator struct {
	provider provider
}

// New picks the provider that has a key: the language model first, then DeepL.
func New(openRouter, deepL config.Client) Translator {
	switch {
	case openRouter.APIKey != "":
		return &translator{provider: &openRouterProvider{
			client: rest.New("OpenRouter", openRouter.BaseURL, requestTimeout),
			apiKey: openRouter.APIKey,
		}}
	case deepL.APIKey != "":
		return &translator{provider: &deepLProvider{
			client: rest.New("DeepL", deepL.BaseURL, requestTimeout),
			apiKey: deepL.APIKey,
		}}
	default:
		return &translator{}
	}
}

// Translate sends one chunk after another: parallel requests run into the rate limit of the provider.
func (t *translator) Translate(ctx context.Context, text string, lang entities.Lang) (string, error) {
	if t.provider == nil {
		return "", errNoKey
	}

	var result strings.Builder

	for _, chunk := range splitBlocks(text, t.provider.chunkLength()) {
		translated, err := t.translateChunk(ctx, chunk, lang)
		if err != nil {
			return "", err
		}

		result.WriteString(translated)
	}

	return result.String(), nil
}

// translateChunk puts the spaces around the chunk back. A model drops them, and two paragraphs of Markdown become one.
func (t *translator) translateChunk(ctx context.Context, chunk string, lang entities.Lang) (string, error) {
	text := strings.TrimSpace(chunk)
	if text == "" {
		return chunk, nil
	}

	before, after, _ := strings.Cut(chunk, text)

	var translated string

	err := retry(ctx, func() error {
		answer, err := t.provider.translateChunk(ctx, text, lang)
		translated = strings.TrimSpace(answer)

		return err
	})
	if err != nil {
		return "", fmt.Errorf("translator: %w", err)
	}

	if translated == "" {
		return "", errEmptyAnswer
	}

	return before + translated + after, nil
}
