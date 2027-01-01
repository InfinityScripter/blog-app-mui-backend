package benchmarks

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

const astra = "gpt-6-3-astra"

var now = moment("2026-12-15T10:00:00Z") //nolint:gochecknoglobals // The moment of every check in these tests.

func TestMerge_FirstSnapshot(t *testing.T) {
	next, changed, err := merge(nil, published(), nil, now)

	require.NoError(t, err)
	require.True(t, changed)
	require.Len(t, next.Trends, len(next.Samples))
	require.Empty(t, next.History)
	require.Equal(
		t,
		[]string{"anthropic:claudeopus5.6", "google:gemini4neon", "openai:gpt6.2astra", "openai:gpt6.3astra"},
		next.FeaturedKeys,
	)
}

func TestMerge_SameDataIsNotPublishedAgain(t *testing.T) {
	first, _, err := merge(nil, published(), nil, now)
	require.NoError(t, err)

	_, changed, err := merge(&first, published(), nil, now.Add(time.Hour))
	require.NoError(t, err)
	require.False(t, changed)

	// A release changes the shortlist before the next measurement arrives.
	release := []entities.CatalogModel{{ID: "release-1", Vendor: "OpenAI", Name: "GPT-6.4 Astra", Released: "2026-12-14"}}
	next, changed, err := merge(&first, published(), release, now.Add(time.Hour))
	require.NoError(t, err)
	require.True(t, changed)
	require.Contains(t, next.FeaturedKeys, "openai:gpt6.4astra")
	require.NotContains(t, next.FeaturedKeys, "openai:gpt6.2astra")
}

func TestMerge_History(t *testing.T) {
	previous := published()
	previous.History = []entities.BenchmarkChange{
		{Date: timestamp.New(now.AddDate(0, 0, -29)), Slug: "recent", Metric: "added"},
		{Date: timestamp.New(now.AddDate(0, 0, -31)), Slug: "old", Metric: "added"},
	}
	incoming := later(previous)
	model := find(&incoming, astra)
	model.InputPrice = new(10.0)
	model.Full["max"] = reading(65, 7)
	model.Full["high"] = reading(60.04, 2)
	model.Code["low"] = reading(30, 1)

	incoming.Samples = append(incoming.Samples, sample("New lab", "Future", "2026-12-13", entities.TierOther))

	next, changed, err := merge(&previous, incoming, nil, now)

	require.NoError(t, err)
	require.True(t, changed)

	at := timestamp.New(now)
	change := entities.BenchmarkChange{Date: at, Name: "GPT-6.3 Astra", Slug: astra}
	price, score, cost, mode := change, change, change, change
	price.Metric, price.Before, price.After = "inputPrice", new(8.0), new(10.0)
	score.Metric, score.Suite, score.Effort, score.Before, score.After = "score", "full", "max", new(64.0), new(65.0)
	cost.Metric, cost.Suite, cost.Effort, cost.Before, cost.After = "cost", "full", "max", new(6.0), new(7.0)
	mode.Metric, mode.Suite, mode.Effort = "mode", "code", "low"

	require.Equal(t, []entities.BenchmarkChange{
		price, score, cost, mode,
		{Date: at, Name: "Future", Slug: "future", Metric: "added"},
		previous.History[0],
	}, next.History)
}

func TestMerge_Refuses(t *testing.T) {
	for name, test := range map[string]struct {
		change func(next *entities.BenchmarkSnapshot)
		err    string
	}{
		"older data": {
			change: func(next *entities.BenchmarkSnapshot) { next.FetchedAt = timestamp.New(moment("2026-12-01T00:00:00Z")) },
			err:    "wrong time",
		},
		"data from the future": {
			change: func(next *entities.BenchmarkSnapshot) { next.FetchedAt = timestamp.New(now.Add(2 * time.Hour)) },
			err:    "wrong time",
		},
		"two versions of one moment": {
			change: func(next *entities.BenchmarkSnapshot) { next.FetchedAt = published().FetchedAt },
			err:    "same time",
		},
		"two families lost": {
			change: func(next *entities.BenchmarkSnapshot) { next.Samples = next.Samples[:len(next.Samples)-2] },
			err:    "incomplete families",
		},
		"a repeated family": {
			change: func(next *entities.BenchmarkSnapshot) { next.Samples = append(next.Samples, next.Samples[0]) },
			err:    "repeats",
		},
		"many measurements lost": {
			change: func(next *entities.BenchmarkSnapshot) {
				for _, slug := range []string{"model-a", "model-b", "model-c", "model-d"} {
					delete(find(next, slug).Full, "max")
				}
			},
			err: "incomplete measurements",
		},
		"one mode of a flagship lost": {
			change: func(next *entities.BenchmarkSnapshot) { delete(find(next, astra).Full, "high") },
			err:    "incomplete flagship",
		},
		"one number of a flagship lost": {
			change: func(next *entities.BenchmarkSnapshot) {
				model := find(next, astra)
				value := model.Full["max"]
				value.Cost = nil
				model.Full["max"] = value
				// The source forgot the class at the same time.
				model.Tier = entities.TierOther
			},
			err: "incomplete flagship",
		},
		"another model behind a slug": {
			change: func(next *entities.BenchmarkSnapshot) { find(next, "model-a").Name = "Different" },
			err:    "another model",
		},
	} {
		t.Run(name, func(t *testing.T) {
			previous := published()
			next := later(previous)
			test.change(&next)

			_, _, err := merge(&previous, next, nil, now)
			require.ErrorContains(t, err, test.err)
		})
	}
}

func TestMerge_SmallLossIsAccepted(t *testing.T) {
	previous := published()
	next := later(previous)
	delete(find(&next, "model-a").Full, "high")
	// This one is a flagship of the past: two newer ones took its place.
	delete(find(&next, "gpt-6-1-astra").Full, "high")

	_, _, err := merge(&previous, next, nil, now)
	require.NoError(t, err)
}

func TestMerge_KeepsTierOfFlagship(t *testing.T) {
	previous := published()
	next := later(previous)
	find(&next, astra).Tier = entities.TierOther
	find(&next, "claude-opus-5-6").Tier = entities.TierMedium
	find(&next, "gpt-6-1-astra").Tier = entities.TierOther

	result, _, err := merge(&previous, next, nil, now)

	require.NoError(t, err)
	require.Equal(t, entities.TierLarge, find(&result, astra).Tier)
	require.Equal(t, entities.TierMedium, find(&result, "claude-opus-5-6").Tier)
	require.Equal(t, entities.TierOther, find(&result, "gpt-6-1-astra").Tier)
	require.Equal(t, entities.TierOther, find(&next, astra).Tier, "the argument must not change")
}

func TestMerge_ProtectsFlagshipThatReturns(t *testing.T) {
	// A release without measurements has pushed the second flagship out of the shortlist.
	release := []entities.CatalogModel{{ID: "release-1", Vendor: "OpenAI", Name: "GPT-6.4 Astra", Released: "2026-12-13"}}
	previous := published()
	next := later(previous)
	// The release is measured, but not as a flagship, so the old one comes back. It must be complete.
	next.Samples = append(next.Samples, sample("OpenAI", "GPT-6.4 Astra", "2026-12-13", entities.TierOther))
	delete(find(&next, "gpt-6-2-astra").Full, "max")

	_, _, err := merge(&previous, next, release, now)
	require.ErrorContains(t, err, "incomplete flagship")
}

func TestMerge_RemembersRetiredSlugs(t *testing.T) {
	previous := published()
	next := later(previous)
	next.Samples = next.Samples[:len(next.Samples)-1]

	missing, _, err := merge(&previous, next, nil, now)
	require.NoError(t, err)
	require.Equal(t, map[string]string{"model-j": "otherlab:modelj"}, missing.RetiredKeys)

	back := later(missing)
	returned, _, err := merge(&missing, back, nil, now.AddDate(0, 0, 1))
	require.NoError(t, err)
	require.Empty(t, returned.RetiredKeys)

	find(&back, "model-j").Name = "Different"

	_, _, err = merge(&missing, back, nil, now.AddDate(0, 0, 1))
	require.ErrorContains(t, err, "another model")
}

func TestMerge_OfficialPrice(t *testing.T) {
	const page = "https://developers.openai.com/api/docs/pricing"

	previous := published()
	incoming := published()
	find(&incoming, astra).InputPrice = new(3.0)
	find(&incoming, astra).PricingSource = page

	next, changed, err := merge(&previous, incoming, nil, now)

	require.NoError(t, err)
	require.True(t, changed)
	require.Equal(t, "2026-12-15", find(&next, astra).PricingDate)

	var prices []float64

	for _, point := range next.Trends {
		if point.Slug == astra {
			prices = append(prices, *point.InputPrice)
		}
	}

	require.Equal(t, []float64{8, 3}, prices)

	// The page does not answer: the official price stays with its date and wins over the price of the source.
	_, changed, err = merge(&next, published(), nil, now.AddDate(0, 0, 1))
	require.NoError(t, err)
	require.False(t, changed)
}

func TestKeepSources_Supplements(t *testing.T) {
	waiting := sample("OpenAI", "GPT-7", "2026-12-14", entities.TierOther)
	waiting.InputPrice = nil
	known := waiting
	known.Context, known.ContextSource = new(2e6), "https://example.com"
	unknown := sample("OpenAI", "GPT-8", "2026-12-14", entities.TierOther)

	next := keepSources(
		entities.BenchmarkSnapshot{Supplements: []entities.BenchmarkSample{known}},
		entities.BenchmarkSnapshot{Supplements: []entities.BenchmarkSample{waiting, unknown}},
		now,
	)

	// A model about which no source knows anything is useless for the site.
	require.Equal(t, []entities.BenchmarkSample{known}, next.Supplements)
}
