package benchmarks

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/benchmarks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	benchmarksservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/benchmarks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

// AdminBenchmarkMonitorGetHandler shows the journal of checks.
type AdminBenchmarkMonitorGetHandler struct {
	benchmarksService benchmarksservice.Service
}

// NewAdminBenchmarkMonitorGetHandler creates the handler.
func NewAdminBenchmarkMonitorGetHandler(benchmarksService benchmarksservice.Service) *AdminBenchmarkMonitorGetHandler {
	return &AdminBenchmarkMonitorGetHandler{benchmarksService: benchmarksService}
}

// Process handles GET /api/admin/benchmark-monitor.
func (h *AdminBenchmarkMonitorGetHandler) Process(
	ctx context.Context,
	_ api.AdminBenchmarkMonitorGetRequestObject,
) (api.AdminBenchmarkMonitorGetResponseObject, error) {
	attempts, err := h.benchmarksService.GetAttempts(ctx)
	if err != nil {
		return nil, err
	}

	requestctx.Header(ctx).Set("Cache-Control", "private, no-store")

	entries := make(api.AdminBenchmarkMonitorGet200JSONResponse, 0, len(attempts))

	for _, attempt := range attempts {
		entries = append(entries, api.MonitorEntry{
			CheckedAt:       timestamp.New(attempt.CheckedAt),
			Status:          api.MonitorEntryStatus(attempt.Status),
			Published:       attempt.Published,
			LastPublishedAt: timestamp.NewPtr(attempt.LastPublishedAt),
			FetchedAt:       timestamp.NewPtr(attempt.FetchedAt),
			Families:        attempt.Families,
			Added:           attempt.Added,
			Sources:         attempt.Sources,
			Error:           attempt.Error,
		})
	}

	return entries, nil
}
