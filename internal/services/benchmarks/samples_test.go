package benchmarks

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/measurements"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

func metrics(score float64) measurements.Metrics {
	return measurements.Metrics{Score: &score, Tokens: new(100.0), TotalTokens: new(1000.0)}
}

func row(family, effort string) measurements.Row {
	return measurements.Row{
		Family: family, Name: family, Lab: "OpenAI", Released: "2026-12-11", Effort: effort, General: metrics(64), Code: new(metrics(55)),
	}
}

func bundle(day string, rows ...measurements.Row) measurements.Bundle {
	return measurements.Bundle{FetchedAt: moment(day + "T12:00:00Z"), SourceHash: strings.Repeat("a", 64), Rows: rows}
}

func TestNewSnapshot_JoinsModes(t *testing.T) {
	onlyCode := row("gpt-7", "persistent")
	onlyCode.General.Tokens = nil
	empty := row("gpt-7", "low")
	empty.General.Tokens, empty.Code = nil, nil
	source := bundle("2026-12-12", row("gpt-7", "max"), onlyCode, empty, row("gpt-7", "turbo"), row("mini", "max"))
	source.Tiers = map[string]entities.Tier{"gpt-7": entities.TierLarge}
	source.Notable = map[string]bool{"mini": true}

	snapshot, skipped, err := newSnapshot(source, nil)

	require.NoError(t, err)
	require.Equal(t, []string{"turbo"}, skipped)
	require.Len(t, snapshot.Samples, 2)

	general := entities.Reading{Score: 64, Tokens: 100, TotalTokens: 1000}
	code := entities.Reading{Score: 55, Tokens: 100, TotalTokens: 1000}

	require.Equal(t, entities.Readings{"max": general}, snapshot.Samples[0].Full)
	require.Equal(t, entities.Readings{"max": code, "persistent": code}, snapshot.Samples[0].Code)
	require.Equal(t, entities.TierLarge, snapshot.Samples[0].Tier)
	require.Equal(t, entities.TierNotable, snapshot.Samples[1].Tier)
}

func TestNewSnapshot_KeepsGeneralScore(t *testing.T) {
	first, _, err := newSnapshot(bundle("2026-12-12", row("gpt-7", "max"), row("gpt-7", "low")), nil)
	require.NoError(t, err)

	partial := row("gpt-7", "max")
	partial.General.Score = nil

	// The day stays the same however long the score is missing.
	state := first
	for _, day := range []string{"2026-12-24", "2026-12-25"} {
		state, _, err = newSnapshot(bundle(day, partial, row("gpt-7", "low")), &state)
		require.NoError(t, err)
		require.Equal(t, first.Samples[0].Full["max"], state.Samples[0].Full["max"])
		require.Equal(t, map[entities.Effort]string{"max": "2026-12-12"}, state.Samples[0].FullAsOf)
	}

	state, _, err = newSnapshot(bundle("2026-12-26", row("gpt-7", "max")), &state)
	require.NoError(t, err)
	require.Nil(t, state.Samples[0].FullAsOf)

	_, _, err = newSnapshot(bundle("2026-12-26", partial), &first)
	require.ErrorContains(t, err, "no fresh general")
}

func TestNewSnapshot_DoesNotMoveScores(t *testing.T) {
	first, _, err := newSnapshot(bundle("2026-12-12", row("gpt-7", "max")), nil)
	require.NoError(t, err)

	for name, change := range map[string]func(row *measurements.Row){
		"another name":   func(row *measurements.Row) { row.Name = "Unrelated" },
		"another family": func(row *measurements.Row) { row.Family = "other" },
		"another mode":   func(row *measurements.Row) { row.Effort = "high" },
		"broken row":     func(row *measurements.Row) { row.General = measurements.Metrics{Score: new(64.0)} },
	} {
		t.Run(name, func(t *testing.T) {
			changed := row("gpt-7", "max")
			changed.General.Score = nil
			change(&changed)

			next, _, err := newSnapshot(bundle("2026-12-13", changed, row("control", "max")), &first)
			require.NoError(t, err)
			require.Empty(t, next.Samples[0].Full)
		})
	}
}

func TestNewSnapshot_Refuses(t *testing.T) {
	renamed, impossible := row("gpt-7", "high"), row("gpt-7", "max")
	renamed.Name = "Different model"
	impossible.General.TotalTokens = new(1.0)

	for name, rows := range map[string][]measurements.Row{
		"a repeated mode":          {row("gpt-7", "max"), row("gpt-7", "max")},
		"two models in one family": {row("gpt-7", "max"), renamed},
		"impossible tokens":        {impossible},
		"only unknown modes":       {row("gpt-7", "turbo")},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := newSnapshot(bundle("2026-12-12", rows...), nil)
			require.Error(t, err)
		})
	}
}

func TestVendorName(t *testing.T) {
	for lab, vendor := range map[string]string{
		"SpaceX": "xAI", "SpaceXAI": "xAI", "Z.ai": "Zhipu AI", "Google DeepMind": "Google", "Cohere": "Cohere",
		"Shanghai Innovation Institute": "Shanghai Innovation Institute",
	} {
		require.Equal(t, vendor, vendorName(measurements.Row{Lab: lab}))
	}
}

func TestWarning(t *testing.T) {
	type check struct {
		hoursAgo int
		status   entities.AttemptStatus
		alerted  int
	}

	const failed, fine = entities.AttemptFailed, entities.AttemptUnchanged

	for name, test := range map[string]struct {
		checks []check
		text   string
	}{
		"first check":                {checks: []check{{0, failed, 0}}},
		"two hours of failures":      {checks: []check{{0, failed, 0}, {1, failed, 0}, {2, fine, 0}}},
		"three hours of failures":    {checks: []check{{0, failed, 0}, {1, failed, 0}, {2, failed, 0}, {3, fine, 0}}, text: alertFailed},
		"no success at all":          {checks: []check{{0, failed, 0}, {1, failed, 0}, {3, failed, 0}}, text: alertFailed},
		"checks did not run":         {checks: []check{{0, fine, 0}, {4, fine, 0}}, text: alertGap},
		"gap is over":                {checks: []check{{0, fine, 0}, {1, fine, 0}, {5, fine, 0}}},
		"owner knows":                {checks: []check{{0, failed, 0}, {1, failed, 5}, {9, fine, 0}}},
		"owner was warned long ago":  {checks: []check{{0, failed, 0}, {1, failed, 0}, {6, failed, 6}, {9, fine, 0}}, text: alertFailed},
		"a success after the alert":  {checks: []check{{0, fine, 0}, {1, failed, 1}, {9, fine, 0}}},
		"a failure after an old gap": {checks: []check{{0, failed, 0}, {1, fine, 0}, {9, fine, 0}}},
	} {
		t.Run(name, func(t *testing.T) {
			attempts := make([]entities.BenchmarkAttempt, 0, len(test.checks))

			for _, item := range test.checks {
				attempt := entities.BenchmarkAttempt{CheckedAt: now.Add(-time.Duration(item.hoursAgo) * time.Hour), Status: item.status}
				if item.alerted > 0 {
					attempt.AlertedAt = new(now.Add(-time.Duration(item.alerted) * time.Hour))
				}

				attempts = append(attempts, attempt)
			}

			require.Equal(t, test.text, warning(attempts, now))
		})
	}
}
