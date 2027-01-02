package benchmarks

import (
	"cmp"
	"regexp"
	"slices"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const picksPerVendor = 2

var versionNumber = regexp.MustCompile(`\d+(?:\.\d+)*`)

type candidate struct {
	id       string
	key      string
	vendor   string
	released string
	score    float64
}

// shortlist returns keys of the newest flagships, two per vendor. A flagship is a measured model of the class Large, or
// a released model of the same family that waits for measurements.
func shortlist(samples []entities.BenchmarkSample, catalog []entities.CatalogModel) []string {
	measured, families := map[string]entities.BenchmarkSample{}, map[string]bool{}

	for _, sample := range samples {
		measured[sample.Key()] = sample

		if sample.Tier == entities.TierLarge {
			families[familyOf(sample.Vendor, sample.Name)] = true
		}
	}

	var candidates []candidate

	known := map[string]bool{}

	// The date of the release feed is more exact than the date of the source, so the catalog goes first.
	for _, model := range catalog {
		key := model.Key()
		known[key] = true

		sample, isMeasured := measured[key]
		if isMeasured && sample.Tier == entities.TierLarge || !isMeasured && families[familyOf(model.Vendor, model.Name)] {
			candidates = append(candidates, candidate{
				id: model.ID, key: key, vendor: entities.VendorName(model.Vendor), released: model.Released, score: bestScore(sample.Full),
			})
		}
	}

	for key, sample := range measured {
		if !known[key] && sample.Tier == entities.TierLarge {
			candidates = append(candidates, candidate{
				id:       sample.Slug,
				key:      key,
				vendor:   entities.VendorName(sample.Vendor),
				released: sample.Released,
				score:    bestScore(sample.Full),
			})
		}
	}

	slices.SortFunc(candidates, func(a, b candidate) int {
		return cmp.Or(cmp.Compare(b.released, a.released), cmp.Compare(b.score, a.score), cmp.Compare(a.id, b.id))
	})

	picks := []string{}
	left := map[string]int{"OpenAI": picksPerVendor, "Anthropic": picksPerVendor, "Google": picksPerVendor}

	for _, item := range candidates {
		if left[item.vendor] > 0 {
			left[item.vendor]--

			picks = append(picks, item.key)
		}
	}

	slices.Sort(picks)

	return picks
}

// familyOf is the key without numbers: GPT-6.4 Astra continues GPT-6.3 Astra, and GPT-6.4 Mini does not.
func familyOf(vendor, name string) string {
	return entities.ModelKey(vendor, versionNumber.ReplaceAllString(name, ""))
}

func bestScore(readings entities.Readings) float64 {
	best := -1.0
	for _, reading := range readings {
		best = max(best, reading.Score)
	}

	return best
}
