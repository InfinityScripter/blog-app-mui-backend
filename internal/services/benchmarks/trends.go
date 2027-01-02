package benchmarks

import (
	"cmp"
	"math"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

// trendDays is how far back the charts of prices go.
const trendDays = 365

// trendPoints is the state of every model with a general measurement. Results that the source did not repeat do not count:
// an old high score must not stand next to a new price.
func trendPoints(snapshot entities.BenchmarkSnapshot) []entities.BenchmarkTrend {
	day := dayOf(snapshot.Observed().Time)
	points := []entities.BenchmarkTrend{}

	for _, sample := range snapshot.Samples {
		general := entities.Readings{}

		for effort, reading := range sample.Full {
			if _, isOld := sample.FullAsOf[effort]; !isOld {
				general[effort] = reading
			}
		}

		best, ok := strongest(general)
		if !ok {
			continue
		}

		// Without a measurement of code the cost stays nil.
		code, _ := strongest(sample.Code)

		points = append(points, entities.BenchmarkTrend{
			Date:        day,
			Slug:        sample.Slug,
			Score:       best.Score,
			Cost:        best.Cost,
			CodeCost:    code.Cost,
			InputPrice:  sample.InputPrice,
			OutputPrice: sample.OutputPrice,
		})
	}

	return points
}

// strongest is the reading with the highest score, then with the lowest cost.
func strongest(readings entities.Readings) (best entities.Reading, ok bool) {
	for _, effort := range entities.AllEfforts() {
		reading, exists := readings[effort]
		if !exists {
			continue
		}

		if !ok || cmp.Or(cmp.Compare(reading.Score, best.Score), cmp.Compare(costOf(best), costOf(reading))) > 0 {
			best, ok = reading, true
		}
	}

	return best, ok
}

func costOf(reading entities.Reading) float64 {
	if reading.Cost == nil {
		return math.Inf(1)
	}

	return *reading.Cost
}

// updateTrends adds the models that changed since their last point.
func updateTrends(previous, next entities.BenchmarkSnapshot) []entities.BenchmarkTrend {
	day := dayOf(next.Observed().Time)
	kept := recentTrends(previous, next.Observed().Time)
	last := map[string]entities.BenchmarkTrend{}

	for _, point := range kept {
		last[point.Slug] = point
	}

	current, changed := map[string]bool{}, []entities.BenchmarkTrend{}

	for _, point := range trendPoints(next) {
		current[point.Slug] = true

		if old, ok := last[point.Slug]; !ok || !sameState(old, point) {
			changed = append(changed, point)
		}
	}

	for _, point := range kept {
		if current[point.Slug] || last[point.Slug].Removed {
			continue
		}

		current[point.Slug] = true
		gone := last[point.Slug]
		gone.Date, gone.Removed = day, true
		changed = append(changed, gone)
	}

	// A second change on the same day replaces the first one.
	replaced := map[string]bool{}
	for _, point := range changed {
		replaced[point.Slug] = true
	}

	trends := make([]entities.BenchmarkTrend, 0, len(kept)+len(changed))

	for _, point := range kept {
		if point.Date != day || !replaced[point.Slug] {
			trends = append(trends, point)
		}
	}

	return append(trends, changed...)
}

// recentTrends leaves points of the last year and, before them, the last older point of every model.
func recentTrends(previous entities.BenchmarkSnapshot, now time.Time) []entities.BenchmarkTrend {
	points := previous.Trends
	if points == nil {
		points = trendPoints(previous)
	}

	start := dayOf(now.AddDate(0, 0, -trendDays))
	positions := map[string]int{}

	var older, recent []entities.BenchmarkTrend

	for _, point := range points {
		if point.Date >= start {
			recent = append(recent, point)

			continue
		}

		if position, ok := positions[point.Slug]; ok {
			older[position] = point

			continue
		}

		positions[point.Slug] = len(older)
		older = append(older, point)
	}

	return append(older, recent...)
}

func sameState(a, b entities.BenchmarkTrend) bool {
	return a.Removed == b.Removed && a.Score == b.Score &&
		sameValue(a.Cost, b.Cost) && sameValue(a.CodeCost, b.CodeCost) &&
		sameValue(a.InputPrice, b.InputPrice) && sameValue(a.OutputPrice, b.OutputPrice)
}
