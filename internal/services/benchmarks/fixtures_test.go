package benchmarks

import (
	"strings"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

func moment(text string) time.Time {
	result, err := time.Parse(time.RFC3339, text)
	if err != nil {
		panic(err)
	}

	return result
}

func reading(score, cost float64) entities.Reading {
	return entities.Reading{Score: score, Tokens: 100, TotalTokens: 1000, Cost: &cost, TotalCost: new(50.0), Seconds: new(9.0)}
}

func sample(vendor, name, released string, tier entities.Tier) entities.BenchmarkSample {
	return entities.BenchmarkSample{
		Name:        name,
		Slug:        strings.NewReplacer(" ", "-", ".", "-").Replace(strings.ToLower(name)),
		Vendor:      vendor,
		Released:    released,
		Context:     new(1e6),
		InputPrice:  new(8.0),
		OutputPrice: new(40.0),
		Tier:        tier,
		Full:        entities.Readings{"high": reading(60, 2), "max": reading(64, 6)},
		Code:        entities.Readings{"max": reading(55, 5)},
	}
}

// published is a small, but complete snapshot with flagships of three vendors. Ten other models make one of them less than a tenth.
func published() entities.BenchmarkSnapshot {
	samples := []entities.BenchmarkSample{
		sample("OpenAI", "GPT-6.3 Astra", "2026-12-11", entities.TierLarge),
		sample("OpenAI", "GPT-6.2 Astra", "2026-10-01", entities.TierLarge),
		sample("OpenAI", "GPT-6.1 Astra", "2026-08-01", entities.TierLarge),
		sample("Anthropic", "Claude Opus 5.6", "2026-12-20", entities.TierLarge),
		sample("Google", "Gemini 4 Neon", "2026-11-18", entities.TierLarge),
	}

	for _, letter := range "abcdefghij" {
		samples = append(samples, sample("Other lab", "Model "+string(letter), "2026-05-05", entities.TierOther))
	}

	return entities.BenchmarkSnapshot{
		FetchedAt:  timestamp.New(moment("2026-12-12T23:00:00Z")),
		SourceHash: strings.Repeat("a", 64),
		Samples:    samples,
	}
}

// later is a copy of the snapshot from the next run of the source.
func later(snapshot entities.BenchmarkSnapshot) entities.BenchmarkSnapshot {
	next := published()
	next.FetchedAt = timestamp.New(snapshot.FetchedAt.Add(24 * time.Hour))
	next.SourceHash = strings.Repeat("b", 64)

	return next
}

func find(snapshot *entities.BenchmarkSnapshot, slug string) *entities.BenchmarkSample {
	for i := range snapshot.Samples {
		if snapshot.Samples[i].Slug == slug {
			return &snapshot.Samples[i]
		}
	}

	panic("no sample " + slug)
}
