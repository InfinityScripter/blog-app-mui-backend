package benchmarks

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

func TestReleaseName(t *testing.T) {
	for _, test := range [][3]string{
		{"Grok-3", "Grok 3 Beta", "Grok 3"},
		{"Gemini 4", "Neon", "Gemini 4 Neon"},
		{"Deep Think", "(18 ноября 2025)", "Deep Think"},
		{"GPT-5", "2026-01-02", "GPT-5"},
		{"GPT-6", "Sol / Terra / Luna", "GPT-6"},
		{"GPT-6", "Preview", "GPT-6"},
		{"Claude Opus", "5.6", "Claude Opus 5.6"},
		{"Claude Opus 5.6", "5.6", "Claude Opus 5.6"},
		{"DeepSeek", "V4.1 (релиз 2026)", "DeepSeek V4.1"},
		{" o3 ", "", "o3"},
	} {
		require.Equal(t, test[2], releaseName(test[0], test[1]), test)
	}
}

func TestNewCatalog(t *testing.T) {
	catalog := newCatalog([]entities.CatalogModel{
		{ID: "release-1", Vendor: "Meta", Name: "Llama", Version: "5", Released: "2026-12-01"},
		{ID: "release-2", Vendor: "Meta", Name: "Llama 5", Released: "2026-06-01"},
		{ID: "release-3", Vendor: "Meta", Name: "Llama 6", Released: "soon"},
		{ID: "llama-5", Vendor: "Meta", Name: "Llama-5", Released: "2026-11-30", Open: true},
	})

	require.Equal(t, []entities.CatalogModel{
		{ID: "release-1", Vendor: "Meta", Name: "Llama 5", Version: "5", Released: "2026-12-01", Open: true},
	}, catalog)
}

func TestWaitingSamples_VendorAliases(t *testing.T) {
	samples := []entities.BenchmarkSample{sample("xAI", "Grok 5", "2026-12-30", entities.TierLarge)}
	catalog := []entities.CatalogModel{
		{ID: "release-1", Vendor: "SpaceX", Name: "Grok 5", Released: "2026-12-30"},
		{ID: "release-2", Vendor: "SpaceX", Name: "Grok 6", Released: "2026-12-31"},
	}

	waiting := waitingSamples(samples, catalog)

	require.Len(t, waiting, 1)
	require.Equal(t, "catalog-release-2", waiting[0].Slug)
}

func TestShortlist(t *testing.T) {
	samples := published().Samples

	require.Equal(t,
		[]string{"anthropic:claudeopus5.6", "google:gemini4neon", "openai:gpt6.2astra", "openai:gpt6.3astra"},
		shortlist(samples, nil))

	// Only the same family continues a flagship. Small models and other vendors stay out.
	catalog := []entities.CatalogModel{
		{ID: "1", Vendor: "OpenAI", Name: "GPT-6.4 Mini", Released: "2026-12-30"},
		{ID: "2", Vendor: "Google DeepMind", Name: "Gemini 5 Neon", Released: "2026-12-30"},
		{ID: "3", Vendor: "Other lab", Name: "Model z", Released: "2026-12-30"},
		// The feed knows that this release was later than the source says.
		{ID: "4", Vendor: "OpenAI", Name: "GPT-6.1 Astra", Released: "2026-12-12"},
	}
	require.Equal(t,
		[]string{"anthropic:claudeopus5.6", "google:gemini4neon", "google:gemini5neon", "openai:gpt6.1astra", "openai:gpt6.3astra"},
		shortlist(samples, catalog))
}

func TestShortlist_SameDay(t *testing.T) {
	var samples []entities.BenchmarkSample

	for name, score := range map[string]float64{"S 60": 60, "S 70": 70, "S 65": 65} {
		model := sample("OpenAI", name, "2026-12-11", entities.TierLarge)
		model.Full = entities.Readings{"high": reading(score, 1)}
		samples = append(samples, model)
	}

	require.Equal(t, []string{"openai:s65", "openai:s70"}, shortlist(samples, nil))
	slices.Reverse(samples)
	require.Equal(t, []string{"openai:s65", "openai:s70"}, shortlist(samples, nil))
}
