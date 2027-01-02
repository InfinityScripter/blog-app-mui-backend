package benchmarks

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	alertsmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/clients/alerts/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/measurements"
	measurementsmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/clients/measurements/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/modelfacts"
	modelfactsmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/clients/modelfacts/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/benchmarks/mocks"
)

func TestService(t *testing.T) {
	suite.Run(t, new(serviceSuite))
}

type serviceSuite struct {
	suite.Suite

	repository   *mocks.MockRepository
	measurements *measurementsmocks.MockClient
	source       *modelfactsmocks.MockSource
	alerts       *alertsmocks.MockClient
	service      Service
	// attempt is the last row of the journal.
	attempt entities.BenchmarkAttempt
}

func (s *serviceSuite) SetupTest() {
	ctrl := gomock.NewController(s.T())
	s.repository = mocks.NewMockRepository(ctrl)
	s.measurements = measurementsmocks.NewMockClient(ctrl)
	s.source = modelfactsmocks.NewMockSource(ctrl)
	s.alerts = alertsmocks.NewMockClient(ctrl)
	s.service = New(s.repository, s.measurements, []modelfacts.Source{s.source}, s.alerts, zap.NewNop())
	s.attempt = entities.BenchmarkAttempt{}

	s.source.EXPECT().Name().Return("Vendor").AnyTimes()
	s.source.EXPECT().URL().Return("https://example.com").AnyTimes()
	s.repository.EXPECT().DoExclusively(gomock.Any(), gomock.Any()).AnyTimes().
		DoAndReturn(func(ctx context.Context, fn func(context.Context) error) (bool, error) { return true, fn(ctx) })
	s.repository.EXPECT().CreateAttempt(gomock.Any(), gomock.Any()).AnyTimes().
		DoAndReturn(func(ctx context.Context, attempt entities.BenchmarkAttempt) error {
			if ctx.Err() == nil {
				s.attempt = attempt
			}

			return ctx.Err()
		})
}

func (s *serviceSuite) failWith(status int, text string, extra map[string]any) {
	_, err := s.service.Refresh(s.T().Context())

	known, ok := errors.AsType[*apperr.Error](err)
	s.Require().True(ok)
	s.Require().Equal(status, known.Status)
	s.Require().Equal(text, known.Message)
	s.Require().Equal(extra, known.Extra)
	s.Require().Equal(entities.AttemptFailed, s.attempt.Status)
	s.Require().Equal(text, *s.attempt.Error)
}

func (s *serviceSuite) TestRefresh_OfficialPriceWithoutMeasurements() {
	// arrange
	previous, _, err := merge(nil, published(), nil, now)
	s.Require().NoError(err)

	s.alerts.EXPECT().IsConfigured().Return(false)
	s.repository.EXPECT().GetSnapshot(gomock.Any()).Return(previous, nil)
	s.repository.EXPECT().GetCatalog(gomock.Any()).Return(nil, nil)
	s.measurements.EXPECT().Get(gomock.Any()).Return(measurements.Bundle{}, errors.New("offline"))
	s.source.EXPECT().Get(gomock.Any(), gomock.Any()).Return(map[string]modelfacts.Facts{
		"openai:gpt6.3astra": {InputPrice: new(3.0), OutputPrice: new(9.0), PricingSource: "https://example.com"},
	}, nil)

	var saved entities.BenchmarkSnapshot

	s.repository.EXPECT().CreateSnapshot(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, snapshot entities.BenchmarkSnapshot, _ time.Time) error {
			saved = snapshot

			return nil
		})

	// act
	s.failWith(http.StatusBadGateway, errMeasurements, map[string]any{"error": errMeasurements, "changed": true})

	// assert
	s.Require().InDelta(3, *find(&saved, astra).InputPrice, 0)
	s.Require().Equal(previous.SourceHash, saved.SourceHash)
	s.Require().True(s.attempt.Published)
	s.Require().Equal([]entities.SourceStatus{
		{Name: measurementsName, URL: measurementsURL, Status: entities.SourceError, Detail: "Using previous measurements"},
		{Name: "Vendor", URL: "https://example.com", Status: entities.SourceOK, Count: 1},
	}, s.attempt.Sources)
}

func (s *serviceSuite) TestRefresh_NothingToShow() {
	s.alerts.EXPECT().IsConfigured().Return(false)
	s.repository.EXPECT().GetSnapshot(gomock.Any()).Return(entities.BenchmarkSnapshot{}, repositories.ErrNotFound)
	s.measurements.EXPECT().Get(gomock.Any()).Return(measurements.Bundle{}, errors.New("offline"))

	s.failWith(http.StatusBadGateway, errMeasurements, map[string]any{"error": errMeasurements, "changed": false})
}

// The repository refuses a cancelled context, so the row proves that the journal has its own.
func (s *serviceSuite) TestRefresh_ServiceStops() {
	ctx, stop := context.WithCancel(s.T().Context())

	s.alerts.EXPECT().IsConfigured().Return(false)
	s.repository.EXPECT().GetSnapshot(gomock.Any()).Return(entities.BenchmarkSnapshot{}, repositories.ErrNotFound)
	s.measurements.EXPECT().Get(gomock.Any()).DoAndReturn(func(ctx context.Context) (measurements.Bundle, error) {
		stop()

		return measurements.Bundle{}, ctx.Err()
	})

	_, err := s.service.Refresh(ctx)

	s.Require().EqualError(err, errStopped)
	s.Require().Equal(entities.AttemptFailed, s.attempt.Status)
	s.Require().Equal(errStopped, *s.attempt.Error)
}

func (s *serviceSuite) TestRefresh_StagesOfFailure() {
	s.alerts.EXPECT().IsConfigured().Return(false).Times(3)
	s.measurements.EXPECT().Get(gomock.Any()).Return(bundle("2026-12-12", row("gpt-7", "max")), nil).Times(2)
	s.source.EXPECT().Get(gomock.Any(), gomock.Any()).Return(nil, errors.New("offline"))

	broken := errors.New("the database is down")
	gomock.InOrder(
		s.repository.EXPECT().GetSnapshot(gomock.Any()).Return(entities.BenchmarkSnapshot{}, broken),
		s.repository.EXPECT().GetSnapshot(gomock.Any()).Return(entities.BenchmarkSnapshot{}, repositories.ErrNotFound).Times(2),
	)
	gomock.InOrder(
		s.repository.EXPECT().GetCatalog(gomock.Any()).Return(nil, broken),
		s.repository.EXPECT().GetCatalog(gomock.Any()).Return(nil, nil),
	)
	s.repository.EXPECT().CreateSnapshot(gomock.Any(), gomock.Any(), gomock.Any()).Return(broken)

	for _, stage := range []string{stageLoad, stageProviders, stagePublish} {
		s.failWith(http.StatusServiceUnavailable, stage, map[string]any{"error": stage})
		s.Require().False(s.attempt.Published)
	}
}

func (s *serviceSuite) TestRefresh_WarnsOwner() {
	for _, delivery := range []error{nil, errors.New("blocked")} {
		s.repository.EXPECT().GetSnapshot(gomock.Any()).Return(entities.BenchmarkSnapshot{}, errors.New("the database is down"))
		s.alerts.EXPECT().IsConfigured().Return(true)
		s.repository.EXPECT().GetAttempts(gomock.Any()).DoAndReturn(func(context.Context) ([]entities.BenchmarkAttempt, error) {
			return []entities.BenchmarkAttempt{s.attempt, {
				CheckedAt: s.attempt.CheckedAt.Add(-alertAfter), Status: entities.AttemptUnchanged,
			}}, nil
		})
		s.alerts.EXPECT().Send(gomock.Any(), alertFailed).Return(delivery)

		// The next check must try again when the message did not arrive.
		if delivery == nil {
			s.repository.EXPECT().SaveAlert(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)
		}

		_, err := s.service.Refresh(s.T().Context())
		s.Require().Error(err)
	}
}

func (s *serviceSuite) TestRefreshHourly_RepeatsInterruptedCheck() {
	s.alerts.EXPECT().IsConfigured().Return(false)
	s.repository.EXPECT().GetAttempts(gomock.Any()).
		Return([]entities.BenchmarkAttempt{{CheckedAt: time.Now(), Status: entities.AttemptFailed, Error: new(errStopped)}}, nil)
	s.repository.EXPECT().GetSnapshot(gomock.Any()).Return(entities.BenchmarkSnapshot{}, errors.New("the database is down"))

	s.Require().Error(s.service.RefreshHourly(s.T().Context()))
	s.Require().Equal(stageLoad, *s.attempt.Error)
}

func (s *serviceSuite) TestRefreshHourly_OneCheckPerHour() {
	synctest.Test(s.T(), func(t *testing.T) {
		// arrange: the clock of synctest starts at midnight
		time.Sleep(50 * time.Minute)

		checkedAt := time.Now()
		s.repository.EXPECT().GetAttempts(gomock.Any()).
			Return([]entities.BenchmarkAttempt{{CheckedAt: checkedAt, Status: entities.AttemptUnchanged}}, nil).Times(2)

		// act and assert
		time.Sleep(9 * time.Minute)
		s.Require().NoError(s.service.RefreshHourly(t.Context()))
		s.Require().Empty(s.attempt.Status)

		s.alerts.EXPECT().IsConfigured().Return(false)
		s.repository.EXPECT().GetSnapshot(gomock.Any()).Return(entities.BenchmarkSnapshot{}, errors.New("the database is down"))
		time.Sleep(time.Minute)
		s.Require().Error(s.service.RefreshHourly(t.Context()))
		s.Require().Equal(time.Now().UTC(), s.attempt.CheckedAt)
	})
}
