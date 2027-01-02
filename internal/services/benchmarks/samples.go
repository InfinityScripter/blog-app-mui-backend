package benchmarks

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/measurements"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

// newSnapshot joins rows of one family into one sample. It also returns the modes that it does not know.
func newSnapshot(
	bundle measurements.Bundle,
	previous *entities.BenchmarkSnapshot,
) (snapshot entities.BenchmarkSnapshot, skipped []string, err error) {
	snapshot = entities.BenchmarkSnapshot{FetchedAt: timestamp.New(bundle.FetchedAt), SourceHash: bundle.SourceHash}
	skipped = []string{}
	positions := map[string]int{}
	hasGeneral := false

	for _, row := range bundle.Rows {
		effort := entities.Effort(row.Effort)
		if !slices.Contains(entities.AllEfforts(), effort) {
			if !slices.Contains(skipped, row.Effort) {
				skipped = append(skipped, row.Effort)
			}

			continue
		}

		general, code, err := readings(row)
		if err != nil {
			return snapshot, nil, fmt.Errorf("family %q: %w", row.Family, err)
		}

		if general == nil && code == nil {
			continue
		}

		position, ok := positions[row.Family]
		if !ok {
			position = len(snapshot.Samples)
			positions[row.Family] = position
			snapshot.Samples = append(snapshot.Samples, newSample(row, bundle))
		}

		sample := &snapshot.Samples[position]
		if err = checkRow(*sample, row, effort); err != nil {
			return snapshot, nil, err
		}

		if code != nil {
			sample.Code[effort] = *code
		}

		if general != nil {
			sample.Full[effort] = *general
			hasGeneral = true
		} else if row.General.Score == nil && previous != nil {
			keepGeneral(sample, effort, *previous)
		}
	}

	if len(snapshot.Samples) == 0 {
		return snapshot, nil, errors.New("no measurements")
	}

	if previous != nil && !hasGeneral {
		return snapshot, nil, errors.New("no fresh general measurements")
	}

	return snapshot, skipped, nil
}

func newSample(row measurements.Row, bundle measurements.Bundle) entities.BenchmarkSample {
	return entities.BenchmarkSample{
		Name:        modelName(row),
		Slug:        row.Family,
		Vendor:      vendorName(row),
		Released:    row.Released,
		Open:        row.Open,
		Context:     row.Context,
		InputPrice:  row.InputPrice,
		OutputPrice: row.OutputPrice,
		Tier:        tierOf(row.Family, bundle),
		Full:        entities.Readings{},
		Code:        entities.Readings{},
	}
}

func checkRow(sample entities.BenchmarkSample, row measurements.Row, effort entities.Effort) error {
	_, hasGeneral := sample.Full[effort]
	_, hasCode := sample.Code[effort]

	if hasGeneral || hasCode || sample.Key() != entities.ModelKey(vendorName(row), row.Name) {
		return fmt.Errorf("family %q has conflicting names or repeated modes", row.Family)
	}

	return nil
}

func modelName(row measurements.Row) string {
	if row.Name == "MiniMax-M3" {
		return "MiniMax M3"
	}

	return row.Name
}

// vendorName translates names of labs to the names in our catalog: filters and links use them.
func vendorName(row measurements.Row) string {
	switch row.Lab {
	case "Kimi":
		return "Moonshot AI"
	case "Z AI", "Z.ai":
		return "Zhipu AI"
	case "InclusionAI":
		return "Ant Group"
	case "Mistral":
		return "Mistral AI"
	case "Thinking Machines":
		return "Thinking Machines Lab"
	case "Shanghai Innovation Institute":
		// The source changed the lab of this release only.
		if row.Family == "nex-n3-flash-preview" {
			return "MOSS AI"
		}
	}

	return entities.VendorName(row.Lab)
}

func tierOf(family string, bundle measurements.Bundle) entities.Tier {
	if tier, ok := bundle.Tiers[family]; ok {
		return tier
	}

	switch {
	case family == "gpt-6-2-astra":
		// The source describes only the newest Astra, but this one is a flagship too.
		return entities.TierLarge
	case bundle.Notable[family]:
		return entities.TierNotable
	default:
		return entities.TierOther
	}
}

// readings returns nil for a group of tests without a full result.
func readings(row measurements.Row) (general, code *entities.Reading, err error) {
	if general, err = newReading(row.General); err != nil || row.Code == nil {
		return general, nil, err
	}

	code, err = newReading(*row.Code)

	return general, code, err
}

func newReading(metrics measurements.Metrics) (*entities.Reading, error) {
	if metrics.Score == nil || metrics.Tokens == nil || metrics.TotalTokens == nil {
		return nil, nil
	}

	if *metrics.TotalTokens < *metrics.Tokens {
		return nil, errors.New("all tokens are less than tokens of one task")
	}

	return &entities.Reading{
		Score:       *metrics.Score,
		Tokens:      *metrics.Tokens,
		TotalTokens: *metrics.TotalTokens,
		Cost:        metrics.Cost,
		TotalCost:   metrics.TotalCost,
		Seconds:     metrics.Seconds,
	}, nil
}

// keepGeneral takes the general result from the previous snapshot with its original day: some rows lose it for a while
// and still have a result for code.
func keepGeneral(sample *entities.BenchmarkSample, effort entities.Effort, previous entities.BenchmarkSnapshot) {
	position := slices.IndexFunc(previous.Samples, func(old entities.BenchmarkSample) bool { return old.Slug == sample.Slug })
	if position < 0 || previous.Samples[position].Key() != sample.Key() {
		return
	}

	old := previous.Samples[position]

	reading, ok := old.Full[effort]
	if !ok {
		return
	}

	day, ok := old.FullAsOf[effort]
	if !ok {
		day = dayOf(previous.FetchedAt.Time)
	}

	if sample.FullAsOf == nil {
		sample.FullAsOf = map[entities.Effort]string{}
	}

	sample.Full[effort] = reading
	sample.FullAsOf[effort] = day
}

func dayOf(moment time.Time) string {
	return moment.UTC().Format(time.DateOnly)
}
