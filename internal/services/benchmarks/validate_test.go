package benchmarks

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

func TestValidate(t *testing.T) {
	// The history and trends may stay empty, but what they have must be complete.
	valid := func() entities.BenchmarkSnapshot {
		snapshot := published()
		snapshot.Samples[0].PricingSource, snapshot.Samples[0].PricingDate = "https://example.com/prices", "2026-12-12"
		snapshot.Supplements = []entities.BenchmarkSample{sample("Lab", "Waiting", "2026-12-30", entities.TierOther)}
		snapshot.Trends = []entities.BenchmarkTrend{{Date: "2026-12-12", Slug: astra, Score: 64}}
		snapshot.History = []entities.BenchmarkChange{{Date: snapshot.FetchedAt, Name: "GPT", Slug: astra, Metric: "added"}}

		return snapshot
	}

	require.NoError(t, Validate(valid()))

	for name, spoil := range map[string]func(snapshot *entities.BenchmarkSnapshot){
		"no date":                 func(s *entities.BenchmarkSnapshot) { s.FetchedAt = timestamp.Timestamp{} },
		"a wrong hash":            func(s *entities.BenchmarkSnapshot) { s.SourceHash = "abc" },
		"no samples":              func(s *entities.BenchmarkSnapshot) { s.Samples = nil },
		"no slug":                 func(s *entities.BenchmarkSnapshot) { s.Samples[1].Slug = "" },
		"no name":                 func(s *entities.BenchmarkSnapshot) { s.Samples[1].Name = "" },
		"no vendor":               func(s *entities.BenchmarkSnapshot) { s.Samples[1].Vendor = "" },
		"a wrong release date":    func(s *entities.BenchmarkSnapshot) { s.Samples[1].Released = "2026-13-01" },
		"a wrong price date":      func(s *entities.BenchmarkSnapshot) { s.Samples[0].PricingDate = "today" },
		"an unknown class":        func(s *entities.BenchmarkSnapshot) { s.Samples[1].Tier = "Huge" },
		"no general group":        func(s *entities.BenchmarkSnapshot) { s.Samples[1].Full = nil },
		"no code group":           func(s *entities.BenchmarkSnapshot) { s.Samples[1].Code = nil },
		"an unknown general mode": func(s *entities.BenchmarkSnapshot) { s.Samples[1].Full["turbo"] = reading(60, 2) },
		"an unknown code mode":    func(s *entities.BenchmarkSnapshot) { s.Samples[1].Code["turbo"] = reading(60, 2) },
		"a script in a link":      func(s *entities.BenchmarkSnapshot) { s.Samples[0].PricingSource = "javascript:alert(1)" },
		"a link without TLS":      func(s *entities.BenchmarkSnapshot) { s.Samples[0].ContextSource = "http://example.com" },
		"a link without a host":   func(s *entities.BenchmarkSnapshot) { s.Samples[0].MetricsSource = "https:///page" },
		"a wrong waiting model":   func(s *entities.BenchmarkSnapshot) { s.Supplements[0].MetricsSource = "javascript:alert(1)" },
		"a trend without a slug":  func(s *entities.BenchmarkSnapshot) { s.Trends[0].Slug = "" },
		"a wrong trend date":      func(s *entities.BenchmarkSnapshot) { s.Trends[0].Date = "2026-12" },
		"a change without a slug": func(s *entities.BenchmarkSnapshot) { s.History[0].Slug = "" },
		"a change of nothing":     func(s *entities.BenchmarkSnapshot) { s.History[0].Metric = "" },
		"a change without a date": func(s *entities.BenchmarkSnapshot) { s.History[0].Date = timestamp.Timestamp{} },
	} {
		t.Run(name, func(t *testing.T) {
			snapshot := valid()
			spoil(&snapshot)

			require.Error(t, Validate(snapshot))
		})
	}
}
