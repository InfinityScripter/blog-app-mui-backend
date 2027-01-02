package translator

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/rest"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

// deepLChunkLength keeps a request under 128 KiB, the limit of DeepL: a Russian letter takes six bytes in a form.
const deepLChunkLength = 20_000

type deepLProvider struct {
	client *rest.Client
	apiKey string
}

type deepLResponse struct {
	Translations []struct {
		Text string `json:"text"`
	} `json:"translations"`
}

func (p *deepLProvider) chunkLength() int {
	return deepLChunkLength
}

func (p *deepLProvider) translateChunk(ctx context.Context, chunk string, lang entities.Lang) (string, error) {
	answer, err := rest.DoJSON[deepLResponse](ctx, p.client, rest.Request{
		Method: http.MethodPost,
		Path:   "/v2/translate",
		Header: http.Header{"Authorization": {"DeepL-Auth-Key " + p.apiKey}},
		Form: url.Values{
			"text":         {chunk},
			"source_lang":  {"RU"},
			"target_lang":  {deepLCode(lang)},
			"tag_handling": {"html"},
		},
	})
	if err != nil {
		return "", err
	}

	if len(answer.Translations) == 0 {
		return "", errEmptyAnswer
	}

	return answer.Translations[0].Text, nil
}

func deepLCode(lang entities.Lang) string {
	if lang == entities.LangEN {
		return "EN-US"
	}

	return strings.ToUpper(string(lang))
}
