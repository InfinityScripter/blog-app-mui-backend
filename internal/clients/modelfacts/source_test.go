package modelfacts

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

// serve answers with texts by path. An unknown path is a 404.
func serve(t *testing.T, pages map[string]string) string {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, ok := pages[r.URL.RequestURI()]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
		}

		_, _ = w.Write([]byte(page))
	}))
	t.Cleanup(server.Close)

	return server.URL
}

const openAIPrices = `### Standard pricing data

| Model | Short context input | Short context output | Long context input |
| --- | --- | --- | --- |
| gpt-6.3-astra | $8.00 | $40.00 | $16.00 |
| gpt-6.2-sol | $2.00 | $10.00 | $4.00 |
| gpt-free | $0.00 | $0.00 | - |
| whisper | $1.00 | $2.00 | - |

| Tool | Input | Output |
| --- | --- | --- |
| gpt-tool | $1.00 | $2.00 |

### Fast pricing data

| Model | Input | Output |
| --- | --- | --- |
| gpt-6.3-astra | $16.00 | $80.00 |
`

func TestOpenAI(t *testing.T) {
	address := serve(t, map[string]string{
		"/api/docs/pricing.md":              openAIPrices,
		"/api/docs/models/gpt-6.3-astra.md": "Model ID: `gpt-6.3-astra`\n- 1,050,000 context window\n- 128,000 max output tokens",
	})
	samples := []entities.BenchmarkSample{
		{Name: "GPT-6.3 Astra", Vendor: "OpenAI", Tier: entities.TierLarge, Released: "2026-12-11"},
		{Name: "GPT-6.2 Sol", Vendor: "OpenAI", Tier: entities.TierLarge, Released: "2026-11-11"},
	}

	facts, err := NewOpenAI(address).Get(t.Context(), samples)

	require.NoError(t, err)
	// The page of Sol is missing, its price stays.
	require.Equal(t, map[string]Facts{
		"openai:gpt6.3astra": {
			InputPrice: new(8.0), OutputPrice: new(40.0), PricingSource: openAIPricing,
			Context: new(1_050_000.0), ContextSource: openAIModels + "gpt-6.3-astra",
		},
		"openai:gpt6.2sol": {InputPrice: new(2.0), OutputPrice: new(10.0), PricingSource: openAIPricing},
	}, facts)
}

func TestOpenAI_PageOfAnotherModel(t *testing.T) {
	var fact Facts

	fact.setOpenAIContext("Model ID: `gpt-6`\n- 400,000 context window", "gpt-6.3-astra")
	require.Nil(t, fact.Context)
}

func TestAnthropic(t *testing.T) {
	address := serve(t, map[string]string{"/docs/en/models/overview.md": "# Models\n\n" + anthropicHeader + `
| :---- | :---- | :---- | :---- | :---- |
| [Claude Opus 5.6](https://example.com) | 1M tokens | 128K tokens | $4 / MTok | $20 / MTok |
| [Claude Haiku 5.5](https://example.com) | 200K tokens | 128K tokens | From $0.10 / MTok | From $0.50 / MTok |
| [Claude Soon](https://example.com) | unknown | 128K tokens | soon / MTok | soon / MTok |

| [Claude Other](https://example.com) | 1M tokens | 128K tokens | $4 / MTok | $20 / MTok |
`})

	facts, err := NewAnthropic(address).Get(t.Context(), nil)

	require.NoError(t, err)
	// "From $0.10" is not the price of the model, but its context is known.
	require.Equal(t, map[string]Facts{
		"anthropic:claudeopus5.6": {
			InputPrice: new(4.0), OutputPrice: new(20.0), PricingSource: anthropicOverview,
			Context: new(1_000_000.0), ContextSource: anthropicOverview,
		},
		"anthropic:claudehaiku5.5": {Context: new(200_000.0), ContextSource: anthropicOverview},
	}, facts)
}

func googleTable(input string) string {
	row := func(name, value string) string {
		return "<tr>\n<th>" + name + "</th><td>Free</td><td>" + value + "</td></tr>"
	}

	return "<table>" + row("Feature", googleTariff) + row("Input price", input) +
		row("Output price (including thinking tokens)", "$15") + "</table>"
}

func TestParseGoogle(t *testing.T) {
	document := "## Gemini 4 Neon {#gemini-4-neon}\nFast.\n\nStandard\n" + googleTable("$3") + "\nBatch\n" + googleTable("$1")
	models := "*   *Model code* **gemini-4-neon**\n*   *Context* **2M tokens**"

	require.Equal(t, map[string]Facts{"google:gemini4neon": {
		InputPrice: new(3.0), OutputPrice: new(15.0), PricingSource: googlePricing,
		Context: new(2_000_000.0), ContextSource: googleModels,
	}}, parseGoogle(document, models))

	require.Empty(t, parseGoogle(strings.Replace(document, "$3", "$3 or $6", 1), ""))
	require.Empty(t, parseGoogle(strings.Replace(document, "Fast.", "This model is deprecated.", 1), ""))
	require.Empty(t, parseGoogle(strings.Replace(document, googleTariff, "Per image", 1), ""))
}

func TestGoogle_OnePageIsEnough(t *testing.T) {
	facts, err := NewGoogle(serve(t, map[string]string{
		"/docs/models": "*   *Model code* **gemini-4-neon**\n*   *Context* **1M tokens**",
	})).Get(t.Context(), nil)
	require.NoError(t, err)
	require.Len(t, facts, 1)

	_, err = NewGoogle(serve(t, nil)).Get(t.Context(), nil)
	require.Error(t, err)
}

// analysisAnswer is one page of two. rows are pairs of a name and a score.
func analysisAnswer(page int, version string, names ...string) string {
	rows := make([]string, 0, len(names))
	for _, name := range names {
		rows = append(rows, fmt.Sprintf(`{"name": %q, "model_creator": {"name": "OpenAI"},
			"evaluations": {"artificial_analysis_intelligence_index": 64},
			"artificial_analysis_intelligence_index_cost": {"cost_per_task": {"total_cost": 1.75}}}`, name))
	}

	return fmt.Sprintf(`{"intelligence_index_version": %s, "pagination": {"page": %d, "total_pages": 2, "has_more": %t}, "data": [%s]}`,
		version, page, page == 1, strings.Join(rows, ","))
}

const (
	analysisFirst  = "/api/v2/language/models/free?page=1"
	analysisSecond = "/api/v2/language/models/free?page=2"
)

func TestAnalysis(t *testing.T) {
	address := serve(t, map[string]string{
		analysisFirst:  analysisAnswer(1, "5", "GPT-6.3 Astra (Max)", "GPT-6.3 Astra (Turbo)", "GPT-5", "Twice (Low)"),
		analysisSecond: analysisAnswer(2, "5", "GPT-6.3 Astra (low)", "Twice (Low)"),
	})

	facts, err := NewAnalysis(address, "key").Get(t.Context(), nil)

	require.NoError(t, err)
	// An unknown mode is skipped. A model with two results for one mode is not clear, so it is out.
	require.Equal(t, map[string]Facts{
		"openai:gpt6.3astra": {MetricsSource: analysisPage, Analysis: []entities.BenchmarkAnalysis{
			{Version: 5, Effort: "low", Score: 64, Cost: new(1.75)},
			{Version: 5, Effort: "max", Score: 64, Cost: new(1.75)},
		}},
		"openai:gpt5": {MetricsSource: analysisPage, Analysis: []entities.BenchmarkAnalysis{
			{Version: 5, Effort: "Default", Score: 64, Cost: new(1.75)},
		}},
	}, facts)
}

func TestAnalysis_Failures(t *testing.T) {
	_, err := NewAnalysis("http://127.0.0.1", "").Get(t.Context(), nil)
	require.ErrorIs(t, err, ErrNotConfigured)

	for name, second := range map[string]string{
		"another version": analysisAnswer(2, "5.1", "GPT-5"),
		"wrong page":      analysisAnswer(1, "5", "GPT-5"),
	} {
		t.Run(name, func(t *testing.T) {
			address := serve(t, map[string]string{analysisFirst: analysisAnswer(1, "5", "GPT-5"), analysisSecond: second})

			_, err := NewAnalysis(address, "key").Get(t.Context(), nil)
			require.Error(t, err)
		})
	}
}

func TestReadAnalysisRow_SkipsRowsWithoutResult(t *testing.T) {
	for _, row := range []string{
		`{"name": "GPT-5", "model_creator": {"name": "OpenAI"}, "evaluations": {"artificial_analysis_intelligence_index": null}}`,
		`{"name": "GPT-5", "model_creator": {"name": "OpenAI"}, "evaluations": {"artificial_analysis_intelligence_index": 101}}`,
		`{"name": "", "model_creator": {"name": "OpenAI"}, "evaluations": {"artificial_analysis_intelligence_index": 5}}`,
		`{"name": 5}`,
	} {
		_, _, _, ok := readAnalysisRow([]byte(row))
		require.False(t, ok, row)
	}
}
