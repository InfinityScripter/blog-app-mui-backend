package setup

import (
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/alerts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/measurements"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/modelfacts"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/benchmarks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/handlers/benchmarks"
	benchmarksrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/benchmarks"
	benchmarksservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/benchmarks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/workers"
)

const (
	benchmarksDelay = time.Minute
	// The service itself allows one check per hour. A shorter interval only closes gaps after a restart.
	benchmarksInterval = 10 * time.Minute
)

func (c *container) registerBenchmarks() error {
	options := c.config.Benchmarks
	service := benchmarksservice.New(
		benchmarksrepo.New(c.blogDB),
		measurements.New(options.MeasurementsURL),
		[]modelfacts.Source{
			modelfacts.NewOpenAI(options.OpenAIURL),
			modelfacts.NewAnthropic(options.AnthropicURL),
			modelfacts.NewGoogle(options.GoogleURL),
			modelfacts.NewAnalysis(options.AnalysisURL, options.AnalysisAPIKey),
		},
		alerts.New(c.config.Clients.Telegram.BaseURL, options.AlertTelegramBotToken, options.AlertTelegramChatID),
		c.logger,
	)

	if options.RefreshEnabled {
		c.workers.Add(workers.Job{
			Name:     "benchmarks",
			Delay:    benchmarksDelay,
			Interval: benchmarksInterval,
			Run:      service.RefreshHourly,
		})
	}

	return c.mount(api.Handlers{
		BenchmarksSnapshotGetHandler:    benchmarks.NewBenchmarksSnapshotGetHandler(service),
		BenchmarksRefreshPostHandler:    benchmarks.NewBenchmarksRefreshPostHandler(service, c.workers),
		AdminBenchmarkMonitorGetHandler: benchmarks.NewAdminBenchmarkMonitorGetHandler(service),
	})
}
