package translator

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/rest"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const (
	translationModel = "openai/gpt-5.6-luna"
	// A model repeats the whole chunk in its answer, so the limit of the answer sets the size of the chunk.
	openRouterChunkLength = 6_000
	maxAnswerTokens       = 8_192
	finishedByLimit       = "length"
)

type openRouterProvider struct {
	client *rest.Client
	apiKey string
}

type completionRequest struct {
	Model       string              `json:"model"`
	MaxTokens   int                 `json:"max_tokens"`
	Temperature float64             `json:"temperature"`
	Messages    []completionMessage `json:"messages"`
}

type completionMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type completionResponse struct {
	Choices []struct {
		Message      completionMessage `json:"message"`
		FinishReason string            `json:"finish_reason"`
	} `json:"choices"`
}

func (p *openRouterProvider) chunkLength() int {
	return openRouterChunkLength
}

func (p *openRouterProvider) translateChunk(ctx context.Context, chunk string, lang entities.Lang) (string, error) {
	answer, err := rest.DoJSON[completionResponse](ctx, p.client, rest.Request{
		Method: http.MethodPost,
		Path:   "/chat/completions",
		Header: http.Header{"Authorization": {"Bearer " + p.apiKey}},
		JSON: completionRequest{
			Model:     translationModel,
			MaxTokens: maxAnswerTokens,
			Messages: []completionMessage{
				{Role: "system", Content: systemPrompt(lang)},
				{Role: "user", Content: chunk},
			},
		},
	})
	if err != nil {
		return "", err
	}

	if len(answer.Choices) == 0 {
		return "", errEmptyAnswer
	}

	// Half of an article must not look like a good translation.
	if answer.Choices[0].FinishReason == finishedByLimit {
		return "", errTruncated
	}

	return answer.Choices[0].Message.Content, nil
}

// systemPrompt is strict about two things: markup must survive, and the answer must be the translation alone,
// because the site shows it as the text of the article.
func systemPrompt(lang entities.Lang) string {
	return strings.Join([]string{
		fmt.Sprintf("You are a translation engine. Translate the user's message from Russian to %s.", languageName(lang)),
		"Output ONLY the translation. No preamble, no notes, no code fences, no quotes around it.",
		"The input may be HTML. Preserve every tag, attribute, entity and whitespace structure exactly; " +
			"translate only the human-readable text between tags.",
		"Never translate code, URLs, file paths, or the contents of <code> and <pre>.",
		"Keep proper nouns, product names and brand names as they are.",
		"If the text is already in the target language, return it unchanged.",
	}, "\n")
}

func languageName(lang entities.Lang) string {
	if lang == entities.LangEN {
		return "English (US)"
	}

	return string(lang)
}
