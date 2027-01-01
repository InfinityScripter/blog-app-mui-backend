package benchmarks

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const (
	// minRetained is the share of families and measurements that must survive one check. A bigger loss means a broken source.
	minRetained = 0.9
	// maxClockSkew forgives a clock of the source that is ahead of ours.
	maxClockSkew = time.Hour
	// minScoreChange is the smallest difference that people see: scores are shown with one digit.
	minScoreChange = 0.05
	historyAge     = 30 * 24 * time.Hour
	maxHistory     = 600
)

// merge prepares the snapshot for publication. It returns false when there is nothing new.
func merge(
	previous *entities.BenchmarkSnapshot,
	incoming entities.BenchmarkSnapshot,
	catalog []entities.CatalogModel,
	now time.Time,
) (entities.BenchmarkSnapshot, bool, error) {
	if previous == nil {
		first := keepSources(entities.BenchmarkSnapshot{}, incoming, now)
		first.FeaturedKeys = shortlist(first.Samples, catalog)
		first.Trends = trendPoints(first)
		first.History = []entities.BenchmarkChange{}

		return first, true, Validate(first)
	}

	next, err := advance(*previous, keepSources(*previous, incoming, now), catalog, now)
	if err != nil {
		return next, false, err
	}

	if previous.Trends != nil && isSame(*previous, next) {
		return next, false, nil
	}

	next.Trends = updateTrends(*previous, next)

	return next, true, Validate(next)
}

func isSame(previous, next entities.BenchmarkSnapshot) bool {
	return next.SourceHash == previous.SourceHash &&
		reflect.DeepEqual(next.Samples, previous.Samples) &&
		(len(next.Supplements) == 0 && len(previous.Supplements) == 0 || reflect.DeepEqual(next.Supplements, previous.Supplements)) &&
		slices.Equal(next.FeaturedKeys, previous.FeaturedKeys)
}

// advance checks that the snapshot is a complete continuation of the previous one, and adds the list of changes.
func advance(
	previous, next entities.BenchmarkSnapshot,
	catalog []entities.CatalogModel,
	now time.Time,
) (entities.BenchmarkSnapshot, error) {
	if err := checkTime(previous, next, now); err != nil {
		return next, err
	}

	current := bySlug(next.Samples)
	if len(current) != len(next.Samples) {
		return next, errors.New("a family repeats")
	}

	retired := maps.Clone(previous.RetiredKeys)
	if retired == nil {
		retired = map[string]string{}
	}

	retained := 0

	for _, sample := range previous.Samples {
		if _, ok := current[sample.Slug]; ok {
			retained++
		} else {
			retired[sample.Slug] = sample.Key()
		}
	}

	if float64(retained) < float64(len(previous.Samples))*minRetained {
		return next, errors.New("incomplete families")
	}

	flagships := keySet(previous.FeaturedKeys, shortlist(previous.Samples, catalog))
	next.Samples = keepTiers(previous, next.Samples, flagships)
	next.FeaturedKeys = shortlist(next.Samples, catalog)

	maps.Copy(flagships, keySet(next.FeaturedKeys))

	if err := checkMeasurements(previous, current, flagships); err != nil {
		return next, err
	}

	changes, err := compare(previous, next, retired)
	if err != nil {
		return next, err
	}

	for slug := range current {
		delete(retired, slug)
	}

	next.RetiredKeys = retired
	next.History = recentHistory(append(changes, previous.History...), next.Observed().Time)

	return next, nil
}

func checkTime(previous, next entities.BenchmarkSnapshot, now time.Time) error {
	before, after := previous.FetchedAt.Time, next.FetchedAt.Time

	switch {
	case after.Before(before), after.Sub(now) > maxClockSkew:
		return errors.New("wrong time of measurements")
	case after.Equal(before) && next.SourceHash != previous.SourceHash:
		return errors.New("different measurements at the same time")
	default:
		return nil
	}
}

func bySlug(samples []entities.BenchmarkSample) map[string]entities.BenchmarkSample {
	index := make(map[string]entities.BenchmarkSample, len(samples))
	for _, sample := range samples {
		index[sample.Slug] = sample
	}

	return index
}

func keySet(lists ...[]string) map[string]bool {
	set := map[string]bool{}

	for _, list := range lists {
		for _, key := range list {
			set[key] = true
		}
	}

	return set
}

// keepTiers keeps the class of a flagship when the source only forgot to describe it. An explicit new class is accepted.
func keepTiers(
	previous entities.BenchmarkSnapshot,
	samples []entities.BenchmarkSample,
	flagships map[string]bool,
) []entities.BenchmarkSample {
	old := bySlug(previous.Samples)
	kept := slices.Clone(samples)

	for i, sample := range kept {
		if sample.Tier == entities.TierOther && flagships[sample.Key()] && old[sample.Slug].Tier == entities.TierLarge {
			kept[i].Tier = entities.TierLarge
		}
	}

	return kept
}

// checkMeasurements refuses a snapshot that lost more than a tenth of the measurements or anything of a flagship.
func checkMeasurements(
	previous entities.BenchmarkSnapshot,
	current map[string]entities.BenchmarkSample,
	flagships map[string]bool,
) error {
	for _, suite := range []entities.Suite{entities.SuiteFull, entities.SuiteCode} {
		count, retained := 0, 0

		for _, sample := range previous.Samples {
			found := current[sample.Slug].Readings(suite)

			for effort, old := range sample.Readings(suite) {
				reading, ok := found[effort]
				count++

				if ok {
					retained++
				}

				if flagships[sample.Key()] && (!ok || lostValue(old, reading)) {
					return fmt.Errorf("incomplete flagship %q, mode %q", sample.Slug, effort)
				}
			}
		}

		if float64(retained) < float64(count)*minRetained {
			return fmt.Errorf("incomplete measurements of the group %q", suite)
		}
	}

	return nil
}

func lostValue(old, reading entities.Reading) bool {
	return old.Cost != nil && reading.Cost == nil ||
		old.TotalCost != nil && reading.TotalCost == nil ||
		old.Seconds != nil && reading.Seconds == nil
}

// compare lists what changed. It refuses a slug that now belongs to another model: saved links would open a wrong page.
func compare(previous, next entities.BenchmarkSnapshot, retired map[string]string) ([]entities.BenchmarkChange, error) {
	changes := []entities.BenchmarkChange{}
	known := bySlug(previous.Samples)

	for _, sample := range next.Samples {
		old, isKnown := known[sample.Slug]

		key := retired[sample.Slug]
		if isKnown {
			key = old.Key()
		}

		if key != "" && key != sample.Key() {
			return nil, fmt.Errorf("the slug %q belongs to another model", sample.Slug)
		}

		base := entities.BenchmarkChange{Date: next.Observed(), Name: sample.Name, Slug: sample.Slug}

		if !isKnown {
			base.Metric = "added"
			changes = append(changes, base)

			continue
		}

		changes = appendValue(changes, base, "inputPrice", old.InputPrice, sample.InputPrice)
		changes = appendValue(changes, base, "outputPrice", old.OutputPrice, sample.OutputPrice)
		changes = append(changes, compareReadings(base, old, sample)...)
	}

	return changes, nil
}

func compareReadings(base entities.BenchmarkChange, old, sample entities.BenchmarkSample) []entities.BenchmarkChange {
	var changes []entities.BenchmarkChange

	for _, suite := range []entities.Suite{entities.SuiteFull, entities.SuiteCode} {
		for _, effort := range entities.AllEfforts() {
			reading, ok := sample.Readings(suite)[effort]
			if !ok {
				continue
			}

			change := base
			change.Suite, change.Effort = suite, effort

			was, ok := old.Readings(suite)[effort]
			if !ok {
				change.Metric = "mode"
				changes = append(changes, change)

				continue
			}

			if math.Abs(was.Score-reading.Score) >= minScoreChange {
				changes = appendValue(changes, change, "score", &was.Score, &reading.Score)
			}

			changes = appendValue(changes, change, "cost", was.Cost, reading.Cost)
		}
	}

	return changes
}

// appendValue adds a change when there is a new value that differs from the old one.
func appendValue(
	changes []entities.BenchmarkChange,
	change entities.BenchmarkChange,
	metric string,
	before, after *float64,
) []entities.BenchmarkChange {
	if after == nil || sameValue(before, after) {
		return changes
	}

	change.Metric, change.Before, change.After = metric, before, after

	return append(changes, change)
}

func sameValue(a, b *float64) bool {
	if a == nil || b == nil {
		return a == b
	}

	return *a == *b
}

func recentHistory(changes []entities.BenchmarkChange, now time.Time) []entities.BenchmarkChange {
	changes = slices.DeleteFunc(changes, func(change entities.BenchmarkChange) bool {
		return now.Sub(change.Date.Time) > historyAge
	})

	return changes[:min(maxHistory, len(changes))]
}
