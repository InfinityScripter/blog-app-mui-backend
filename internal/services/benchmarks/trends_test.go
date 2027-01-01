package benchmarks

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

func snapshotOf(day string, samples ...entities.BenchmarkSample) entities.BenchmarkSnapshot {
	return entities.BenchmarkSnapshot{FetchedAt: timestamp.New(moment(day + "T12:00:00Z")), Samples: samples}
}

func TestTrendPoints_IgnoresOldScores(t *testing.T) {
	model := sample("OpenAI", "GPT-7", "2026-12-14", entities.TierLarge)
	model.Full = entities.Readings{"max": reading(80, 1), "low": reading(40, 3), "high": reading(40, 2)}
	model.FullAsOf = map[entities.Effort]string{"max": "2026-12-12"}
	onlyCode := sample("OpenAI", "Codex", "2026-12-14", entities.TierLarge)
	onlyCode.Full = entities.Readings{}

	// Of two equal scores the cheaper one counts.
	require.Equal(t, []entities.BenchmarkTrend{{
		Date: "2026-12-24", Slug: "gpt-7", Score: 40, Cost: new(2.0), CodeCost: new(5.0), InputPrice: new(8.0), OutputPrice: new(40.0),
	}}, trendPoints(snapshotOf("2026-12-24", model, onlyCode)))
}

func TestUpdateTrends_GapAndReturn(t *testing.T) {
	model := sample("OpenAI", "GPT-7", "2026-12-01", entities.TierLarge)
	other := sample("OpenAI", "GPT-8", "2026-12-01", entities.TierLarge)
	state := snapshotOf("2026-12-12", model, other)

	for _, next := range []entities.BenchmarkSnapshot{
		snapshotOf("2026-12-13", other),
		snapshotOf("2026-12-14", other),
		snapshotOf("2026-12-15", model, other),
	} {
		next.Trends = updateTrends(state, next)
		state = next
	}

	days := map[string]bool{}

	for _, point := range state.Trends {
		if point.Slug == model.Slug {
			days[point.Date] = point.Removed
		}
	}

	require.Equal(t, map[string]bool{"2026-12-12": false, "2026-12-13": true, "2026-12-15": false}, days)
	require.Len(t, state.Trends, 4)
}

func TestUpdateTrends_LastChangeOfTheDayWins(t *testing.T) {
	model := sample("OpenAI", "GPT-7", "2026-12-01", entities.TierLarge)
	state := snapshotOf("2026-12-12", model)

	for _, price := range []float64{7, 6} {
		model.InputPrice = new(price)
		next := snapshotOf("2026-12-13", model)
		next.Trends = updateTrends(state, next)
		state = next
	}

	require.Len(t, state.Trends, 2)
	require.InDelta(t, 6, *state.Trends[1].InputPrice, 0)
}

func TestUpdateTrends_KeepsOneYear(t *testing.T) {
	model := sample("OpenAI", "GPT-7", "2025-01-01", entities.TierLarge)
	point := trendPoints(snapshotOf("2026-12-12", model))[0]

	var trends []entities.BenchmarkTrend

	for _, day := range []string{"2025-01-01", "2025-02-01", "2025-12-13", "2026-06-01"} {
		point.Date = day
		trends = append(trends, point)
	}

	previous := snapshotOf("2026-12-12", model)
	previous.Trends = trends

	// The last point before the year says what the state was when the year began.
	require.Equal(t, trends[1:], updateTrends(previous, snapshotOf("2026-12-13", model)))
}
