package benchmarks

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/modelfacts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

const (
	// checkTimeout is shorter than the write timeout of the server: a manual check must be able to answer.
	checkTimeout = 75 * time.Second
	// factsTimeout leaves time to publish when a page of a vendor hangs.
	factsTimeout = 20 * time.Second
	// journalTimeout is shorter than the shutdown of the service: a stopped check still writes its row.
	journalTimeout = 10 * time.Second

	measurementsName = "Slopalytics"
	measurementsURL  = "https://slopalytics.com/"

	errMeasurements = "Slopalytics unavailable"
	stageLoad       = "Loading measurements"
	stageProviders  = "Loading catalog and providers"
	stagePublish    = "Validating and publishing"
	errStopped      = "The service is stopping"
)

// check runs once and always leaves a row in the journal.
func (s *service) check(ctx context.Context) (Result, error) {
	attempt := entities.BenchmarkAttempt{
		CheckedAt: time.Now().UTC().Truncate(time.Millisecond),
		Status:    entities.AttemptFailed,
		Added:     []string{},
		Sources:   []entities.SourceStatus{{Name: measurementsName, URL: measurementsURL, Status: entities.SourceError}},
	}

	limited, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	result, err := s.run(limited, &attempt)
	if err != nil && ctx.Err() != nil {
		// The sources are not guilty.
		err = failure(http.StatusServiceUnavailable, errStopped)
	}

	if err != nil {
		attempt.Error = new(err.Error())
	}

	journal, cancelJournal := context.WithTimeout(context.WithoutCancel(ctx), journalTimeout)
	defer cancelJournal()

	// A published snapshot stays published, so a broken journal does not change the answer.
	if journalErr := s.record(journal, attempt); journalErr != nil {
		s.logger.Error("Cannot write the journal of measurements", zap.Error(journalErr))
	}

	return result, err
}

// run returns errors with a text for the journal and for the client. Details go to the log.
func (s *service) run(ctx context.Context, attempt *entities.BenchmarkAttempt) (Result, error) {
	previous, err := s.GetSnapshot(ctx)
	if err != nil {
		return Result{}, s.stop(stageLoad, err)
	}

	if previous != nil && previous.PublishedAt != nil {
		attempt.LastPublishedAt = &previous.PublishedAt.Time
	}

	incoming, skipped, sourceErr := s.measure(ctx, previous)
	source := &attempt.Sources[0]

	switch {
	case sourceErr == nil:
		source.Status, source.Count = entities.SourceOK, len(incoming.Samples)
	case previous == nil:
		return Result{}, failure(http.StatusBadGateway, errMeasurements).With("changed", false)
	default:
		// Official prices can still change, so the check goes on with the measurements that we have.
		source.Detail = "Using previous measurements"
		incoming = *previous
	}

	attempt.FetchedAt = &incoming.FetchedAt.Time
	attempt.Families = len(incoming.Samples)

	models, err := s.repository.GetCatalog(ctx)
	if err != nil {
		return Result{}, s.stop(stageProviders, err)
	}

	catalog := newCatalog(models)
	enriched, sources := s.enrich(ctx, incoming, catalog)
	attempt.Sources = append(attempt.Sources, sources...)

	if err = s.publish(ctx, previous, enriched, catalog, attempt); err != nil {
		return Result{}, s.stop(stagePublish, err)
	}

	if sourceErr != nil {
		return Result{}, failure(http.StatusBadGateway, errMeasurements).With("changed", attempt.Published)
	}

	attempt.Status = entities.AttemptUnchanged
	if attempt.Published {
		attempt.Status = entities.AttemptChanged
	}

	return Result{
		Changed:        attempt.Published,
		SkippedEfforts: skipped,
		FetchedAt:      incoming.FetchedAt.Time,
		Families:       attempt.Families,
		Sources:        attempt.Sources,
	}, nil
}

func (s *service) stop(stage string, err error) error {
	s.logger.Error("A check of measurements failed", zap.String("stage", stage), zap.Error(err))

	return failure(http.StatusServiceUnavailable, stage)
}

func (s *service) measure(
	ctx context.Context,
	previous *entities.BenchmarkSnapshot,
) (snapshot entities.BenchmarkSnapshot, skipped []string, err error) {
	bundle, err := s.measurements.Get(ctx)
	if err == nil {
		snapshot, skipped, err = newSnapshot(bundle, previous)
	}

	if err != nil {
		s.logger.Warn("Cannot use new measurements", zap.Error(err))
	}

	return snapshot, skipped, err
}

// publish saves the snapshot when it differs from the previous one and writes the result to the attempt.
func (s *service) publish(
	ctx context.Context,
	previous *entities.BenchmarkSnapshot,
	incoming entities.BenchmarkSnapshot,
	catalog []entities.CatalogModel,
	attempt *entities.BenchmarkAttempt,
) error {
	publishedAt := time.Now().UTC().Truncate(time.Millisecond)

	next, changed, err := merge(previous, incoming, catalog, publishedAt)
	if err != nil || !changed {
		return err
	}

	next.PublishedAt = timestamp.NewPtr(&publishedAt)

	if err = s.repository.CreateSnapshot(ctx, next, publishedAt); err != nil {
		return err
	}

	attempt.Published = true
	attempt.LastPublishedAt = &publishedAt
	attempt.Added = addedNames(previous, next)

	return nil
}

func addedNames(previous *entities.BenchmarkSnapshot, next entities.BenchmarkSnapshot) []string {
	known := map[string]bool{}

	if previous != nil {
		for _, sample := range previous.Samples {
			known[sample.Slug] = true
		}
	}

	names := []string{}

	for _, sample := range next.Samples {
		if !known[sample.Slug] {
			names = append(names, sample.Name)
		}
	}

	return names
}

// enrich adds facts of vendors to the measured models and to the released models that wait for measurements.
func (s *service) enrich(
	ctx context.Context,
	snapshot entities.BenchmarkSnapshot,
	catalog []entities.CatalogModel,
) (entities.BenchmarkSnapshot, []entities.SourceStatus) {
	ctx, cancel := context.WithTimeout(ctx, factsTimeout)
	defer cancel()

	var group sync.WaitGroup

	measured := len(snapshot.Samples)
	samples := append(snapshot.Samples[:measured:measured], waitingSamples(snapshot.Samples, catalog)...)
	facts := make([]map[string]modelfacts.Facts, len(s.sources))
	statuses := make([]entities.SourceStatus, len(s.sources))

	for i, source := range s.sources {
		group.Go(func() { facts[i], statuses[i] = s.ask(ctx, source, samples) })
	}

	group.Wait()

	enriched := make([]entities.BenchmarkSample, 0, len(samples))

	for _, sample := range samples {
		for _, known := range facts {
			if fact, ok := known[sample.Key()]; ok {
				fact.Apply(&sample)
			}
		}

		enriched = append(enriched, sample)
	}

	snapshot.Samples, snapshot.Supplements = enriched[:measured:measured], enriched[measured:]

	return snapshot, statuses
}

func (s *service) ask(
	ctx context.Context,
	source modelfacts.Source,
	samples []entities.BenchmarkSample,
) (map[string]modelfacts.Facts, entities.SourceStatus) {
	status := entities.SourceStatus{Name: source.Name(), URL: source.URL(), Status: entities.SourceError}

	facts, err := source.Get(ctx, samples)
	if errors.Is(err, modelfacts.ErrNotConfigured) {
		status.Status = entities.SourceUnconfigured

		return nil, status
	}

	if err != nil {
		s.logger.Warn("A source of model facts failed", zap.String("source", source.Name()), zap.Error(err))

		status.Detail = "Source unavailable or invalid response"

		return nil, status
	}

	for _, sample := range samples {
		if _, ok := facts[sample.Key()]; ok {
			status.Count++
		}
	}

	if status.Count == 0 {
		status.Detail = "No matching rows"

		return nil, status
	}

	status.Status = entities.SourceOK

	return facts, status
}
