// Package llmstats answers requests about statistics of language models.
package llmstats

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/llmstats"
	llmstatsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/llmstats"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

// AdminLlmStatsSnapshotGetHandler returns the last bundle.
type AdminLlmStatsSnapshotGetHandler struct {
	statsService llmstatsservice.Service
}

// NewAdminLlmStatsSnapshotGetHandler creates the handler.
func NewAdminLlmStatsSnapshotGetHandler(statsService llmstatsservice.Service) *AdminLlmStatsSnapshotGetHandler {
	return &AdminLlmStatsSnapshotGetHandler{statsService: statsService}
}

// Process handles GET /api/admin/llm-stats/snapshot.
func (h *AdminLlmStatsSnapshotGetHandler) Process(
	ctx context.Context,
	_ api.AdminLlmStatsSnapshotGetRequestObject,
) (api.AdminLlmStatsSnapshotGetResponseObject, error) {
	snapshot, err := h.statsService.GetSnapshot(ctx)
	if err != nil {
		return nil, err
	}

	response := api.AdminLlmStatsSnapshotGet200JSONResponse{Success: true}
	if snapshot != nil {
		response.Data = api.Snapshot{Bundle: &snapshot.Bundle, PushedAt: timestamp.NewPtr(&snapshot.PushedAt)}
	}

	return response, nil
}
