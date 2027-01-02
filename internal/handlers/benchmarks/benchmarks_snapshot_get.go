// Package benchmarks answers requests about measurements of language models.
package benchmarks

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/benchmarks"
	benchmarksservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/benchmarks"
)

// BenchmarksSnapshotGetHandler shows the last published measurements.
type BenchmarksSnapshotGetHandler struct {
	benchmarksService benchmarksservice.Service
}

// NewBenchmarksSnapshotGetHandler creates the handler.
func NewBenchmarksSnapshotGetHandler(benchmarksService benchmarksservice.Service) *BenchmarksSnapshotGetHandler {
	return &BenchmarksSnapshotGetHandler{benchmarksService: benchmarksService}
}

// Process handles GET /api/benchmarks/snapshot.
func (h *BenchmarksSnapshotGetHandler) Process(
	ctx context.Context,
	_ api.BenchmarksSnapshotGetRequestObject,
) (api.BenchmarksSnapshotGetResponseObject, error) {
	snapshot, err := h.benchmarksService.GetSnapshot(ctx)
	if err != nil {
		return nil, err
	}

	return api.BenchmarksSnapshotGet200JSONResponse{Snapshot: snapshot}, nil
}
