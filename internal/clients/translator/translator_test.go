package translator

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/rest"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

type received struct {
	path          string
	authorization string
	body          []byte
}

// startProvider answers every request with the next text and remembers the requests.
func startProvider(t *testing.T, answers ...string) (config.Client, *[]received) {
	t.Helper()

	requests := &[]received{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*requests = append(*requests, received{path: r.URL.Path, authorization: r.Header.Get("Authorization"), body: body})

		_, _ = io.WriteString(w, answers[len(*requests)-1])
	}))
	t.Cleanup(server.Close)

	return config.Client{BaseURL: server.URL, APIKey: "key"}, requests
}

func completion(text, reason string) string {
	return fmt.Sprintf(`{"choices": [{"message": {"content": %q}, "finish_reason": %q}]}`, text, reason)
}

func TestOpenRouterComesFirst(t *testing.T) {
	// arrange
	openRouter, requests := startProvider(t, completion("<p>Hello</p>", "stop"))

	// act
	text, err := New(openRouter, config.Client{BaseURL: "http://deepl.invalid", APIKey: "key"}).
		Translate(t.Context(), "<p>Привет</p>", entities.LangEN)

	// assert
	require.NoError(t, err)
	require.Equal(t, "<p>Hello</p>", text)
	require.Len(t, *requests, 1)
	require.Equal(t, "/chat/completions", (*requests)[0].path)
	require.Equal(t, "Bearer key", (*requests)[0].authorization)

	var body struct {
		Model       string
		MaxTokens   int `json:"max_tokens"`
		Temperature *float64
		Messages    []completionMessage
	}
	require.NoError(t, json.Unmarshal((*requests)[0].body, &body))
	require.Equal(t, "openai/gpt-5.6-luna", body.Model)
	require.Equal(t, 8192, body.MaxTokens)
	require.Equal(t, new(0.0), body.Temperature)
	require.Len(t, body.Messages, 2)
	require.Equal(t, "system", body.Messages[0].Role)
	require.Contains(t, body.Messages[0].Content, "from Russian to English (US)")
	require.Equal(t, completionMessage{Role: "user", Content: "<p>Привет</p>"}, body.Messages[1])
}

func TestDeepLWorksWithoutOpenRouter(t *testing.T) {
	deepL, requests := startProvider(t, `{"translations": [{"text": "Hello"}]}`)

	text, err := New(config.Client{}, deepL).Translate(t.Context(), "Привет", entities.LangEN)

	require.NoError(t, err)
	require.Equal(t, "Hello", text)
	require.Equal(t, []received{{
		path:          "/v2/translate",
		authorization: "DeepL-Auth-Key key",
		body:          []byte("source_lang=RU&tag_handling=html&target_lang=EN-US&text=%D0%9F%D1%80%D0%B8%D0%B2%D0%B5%D1%82"),
	}}, *requests)
}

func TestTranslateNeedsKey(t *testing.T) {
	_, err := New(config.Client{}, config.Client{}).Translate(t.Context(), "Привет", entities.LangEN)

	require.ErrorIs(t, err, errNoKey)
}

func TestTranslateWithoutText(t *testing.T) {
	openRouter, requests := startProvider(t)

	for _, text := range []string{"", " \n\n"} {
		translated, err := New(openRouter, config.Client{}).Translate(t.Context(), text, entities.LangEN)

		require.NoError(t, err)
		require.Equal(t, text, translated)
	}

	require.Empty(t, *requests)
}

func TestTranslateJoinsChunks(t *testing.T) {
	// arrange: two blocks are a little longer than one chunk, the model drops the empty line between them
	openRouter, requests := startProvider(t, completion("one", "stop"), completion("two\n", "stop"))

	// act
	text, err := New(openRouter, config.Client{}).
		Translate(t.Context(), strings.Repeat("а", 3000)+"\n\n"+strings.Repeat("б", 3000), entities.LangEN)

	// assert
	require.NoError(t, err)
	require.Equal(t, "one\n\ntwo", text)
	require.Len(t, *requests, 2)
}

func TestDeepLRequestsStayUnderTheLimit(t *testing.T) {
	// arrange
	const maxBodyBytes = 128 << 10

	article := strings.Repeat("<p>"+strings.Repeat("щ", 1000)+"</p>", 60)
	deepL, requests := startProvider(t,
		`{"translations": [{"text": "one"}]}`,
		`{"translations": [{"text": "two"}]}`,
		`{"translations": [{"text": "three"}]}`,
		`{"translations": [{"text": "four"}]}`,
	)

	// act
	text, err := New(config.Client{}, deepL).Translate(t.Context(), article, entities.LangEN)

	// assert
	require.NoError(t, err)
	require.Equal(t, "onetwothreefour", text)

	var sent strings.Builder

	for _, request := range *requests {
		require.Less(t, len(request.body), maxBodyBytes)

		form, err := url.ParseQuery(string(request.body))
		require.NoError(t, err)
		sent.WriteString(form.Get("text"))
	}

	require.Equal(t, article, sent.String())
}

func TestTranslateRefusesBadAnswers(t *testing.T) {
	cases := []struct {
		name   string
		answer string
		want   error
	}{
		{name: "truncated", answer: completion("Beginning", "length"), want: errTruncated},
		{name: "empty", answer: completion("", "stop"), want: errEmptyAnswer},
		{name: "only spaces", answer: completion(" \n", "stop"), want: errEmptyAnswer},
		{name: "no choices", answer: `{"choices": []}`, want: errEmptyAnswer},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			openRouter, _ := startProvider(t, tc.answer)

			_, err := New(openRouter, config.Client{}).Translate(t.Context(), "Привет", entities.LangEN)

			require.ErrorIs(t, err, tc.want)
		})
	}

	t.Run("DeepL without translations", func(t *testing.T) {
		deepL, _ := startProvider(t, `{"translations": []}`)

		_, err := New(config.Client{}, deepL).Translate(t.Context(), "Привет", entities.LangEN)

		require.ErrorIs(t, err, errEmptyAnswer)
	})
}

func TestTranslateReportsRefusal(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	_, err := New(config.Client{BaseURL: server.URL, APIKey: "key"}, config.Client{}).
		Translate(t.Context(), "Привет", entities.LangEN)

	var refusal *rest.StatusError

	require.ErrorAs(t, err, &refusal)
	require.Equal(t, http.StatusUnauthorized, refusal.Status)
}
