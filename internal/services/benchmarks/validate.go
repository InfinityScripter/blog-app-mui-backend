package benchmarks

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

var hashPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

// Validate checks a snapshot before it reaches the site. It is the only check for a file that an operator loads.
func Validate(snapshot entities.BenchmarkSnapshot) error {
	if snapshot.FetchedAt.IsZero() || !hashPattern.MatchString(snapshot.SourceHash) || len(snapshot.Samples) == 0 {
		return errors.New("the snapshot has no date, hash or samples")
	}

	for _, sample := range slices.Concat(snapshot.Samples, snapshot.Supplements) {
		if err := validateSample(sample); err != nil {
			return fmt.Errorf("sample %q: %w", sample.Slug, err)
		}
	}

	for _, point := range snapshot.Trends {
		if point.Slug == "" || !isDay(point.Date) {
			return fmt.Errorf("trend %q: wrong slug or date", point.Slug)
		}
	}

	for _, change := range snapshot.History {
		if change.Slug == "" || change.Metric == "" || change.Date.IsZero() {
			return fmt.Errorf("history %q: wrong slug, metric or date", change.Slug)
		}
	}

	return nil
}

func validateSample(sample entities.BenchmarkSample) error {
	if sample.Slug == "" || sample.Name == "" || sample.Vendor == "" {
		return errors.New("no slug, name or vendor")
	}

	if !isDay(sample.Released) || sample.PricingDate != "" && !isDay(sample.PricingDate) {
		return errors.New("wrong date")
	}

	switch sample.Tier {
	case entities.TierLarge, entities.TierMedium, entities.TierSmall, entities.TierNotable, entities.TierOther:
	default:
		return fmt.Errorf("unknown size class %q", sample.Tier)
	}

	if sample.Full == nil || sample.Code == nil {
		return errors.New("no groups of measurements")
	}

	for _, suite := range []entities.Suite{entities.SuiteFull, entities.SuiteCode} {
		for effort := range sample.Readings(suite) {
			if !slices.Contains(entities.AllEfforts(), effort) {
				return fmt.Errorf("unknown mode %q", effort)
			}
		}
	}

	// The site shows these addresses as links.
	for _, source := range []string{sample.PricingSource, sample.ContextSource, sample.MetricsSource} {
		if address, err := url.Parse(source); source != "" && (err != nil || address.Scheme != "https" || address.Host == "") {
			return fmt.Errorf("wrong source %q", source)
		}
	}

	return nil
}

func isDay(text string) bool {
	_, err := time.Parse(time.DateOnly, text)

	return err == nil
}
