package benchmarks

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/benchmarks"
	benchmarksservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/benchmarks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/workers"
)

// BenchmarksRefreshPostHandler checks the sources at the request of an admin.
type BenchmarksRefreshPostHandler struct {
	benchmarksService benchmarksservice.Service
	workers           *workers.Pool
}

// NewBenchmarksRefreshPostHandler creates the handler.
func NewBenchmarksRefreshPostHandler(
	benchmarksService benchmarksservice.Service,
	pool *workers.Pool,
) *BenchmarksRefreshPostHandler {
	return &BenchmarksRefreshPostHandler{benchmarksService: benchmarksService, workers: pool}
}

// Process handles POST /api/benchmarks/refresh.
func (h *BenchmarksRefreshPostHandler) Process(
	ctx context.Context,
	_ api.BenchmarksRefreshPostRequestObject,
) (api.BenchmarksRefreshPostResponseObject, error) {
	// A closed page must not turn a started check into a failed one. The service has its own time limit.
	ctx, cancel := h.workers.Detach(ctx)
	defer cancel()

	result, err := h.benchmarksService.Refresh(ctx)
	if err != nil {
		return nil, err
	}

	return api.BenchmarksRefreshPost200JSONResponse{
		Changed:        result.Changed,
		SkippedEfforts: result.SkippedEfforts,
		FetchedAt:      timestamp.New(result.FetchedAt),
		Families:       result.Families,
		Sources:        result.Sources,
	}, nil
}
