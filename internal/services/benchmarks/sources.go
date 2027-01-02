package benchmarks

import (
	"slices"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

// keepSources returns the snapshot with official facts of the previous one where the sources did not answer now.
func keepSources(previous, incoming entities.BenchmarkSnapshot, now time.Time) entities.BenchmarkSnapshot {
	known := map[string]entities.BenchmarkSample{}
	for _, sample := range slices.Concat(previous.Samples, previous.Supplements) {
		known[sample.Key()] = sample
	}

	day := dayOf(now)

	samples := make([]entities.BenchmarkSample, 0, len(incoming.Samples))
	for _, sample := range incoming.Samples {
		samples = append(samples, keepFacts(known[sample.Key()], sample, day))
	}

	var supplements []entities.BenchmarkSample

	for _, sample := range incoming.Supplements {
		sample = keepFacts(known[sample.Key()], sample, day)
		if sample.PricingSource != "" || sample.ContextSource != "" || sample.Analysis != nil {
			supplements = append(supplements, sample)
		}
	}

	incoming.Samples, incoming.Supplements = samples, supplements
	incoming.ObservedAt = timestamp.NewPtr(&now)

	return incoming
}

func keepFacts(old, sample entities.BenchmarkSample, day string) entities.BenchmarkSample {
	if sample.Analysis == nil && old.Analysis != nil {
		sample.Analysis, sample.MetricsSource = old.Analysis, old.MetricsSource
	}

	if sample.ContextSource == "" && old.ContextSource != "" {
		sample.Context, sample.ContextSource = old.Context, old.ContextSource
	}

	if sample.PricingSource == "" && old.PricingSource != "" {
		sample.InputPrice, sample.OutputPrice, sample.PricingSource = old.InputPrice, old.OutputPrice, old.PricingSource
	}

	if sample.PricingSource == "" {
		return sample
	}

	// The day says since when we know this price, so the same price keeps it.
	sample.PricingDate = day

	if old.PricingSource == sample.PricingSource && old.PricingDate != "" &&
		sameValue(old.InputPrice, sample.InputPrice) && sameValue(old.OutputPrice, sample.OutputPrice) {
		sample.PricingDate = old.PricingDate
	}

	return sample
}
