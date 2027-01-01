package changelog

import (
	"context"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/changelog"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	changelogservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/changelog"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// ChangelogNewPostHandler adds a release.
type ChangelogNewPostHandler struct {
	changelogService changelogservice.Service
	auditService     auditservice.Service
}

// NewChangelogNewPostHandler creates the handler.
func NewChangelogNewPostHandler(
	changelogService changelogservice.Service,
	auditService auditservice.Service,
) *ChangelogNewPostHandler {
	return &ChangelogNewPostHandler{changelogService: changelogService, auditService: auditService}
}

// Process handles POST /api/changelog/new.
func (h *ChangelogNewPostHandler) Process(
	ctx context.Context,
	request api.ChangelogNewPostRequestObject,
) (api.ChangelogNewPostResponseObject, error) {
	release, err := h.changelogService.CreateRelease(ctx, entities.ModelRelease{
		Slug:          strings.TrimSpace(utils.Value(request.Body.Slug)),
		Vendor:        strings.TrimSpace(request.Body.Vendor),
		Model:         strings.TrimSpace(request.Body.Model),
		Version:       strings.TrimSpace(request.Body.Version),
		ReleasedAt:    request.Body.ReleasedAt.Time,
		ContextTokens: utils.Int(request.Body.ContextTokens),
		PriceIn:       request.Body.PriceIn,
		PriceOut:      request.Body.PriceOut,
		Changes:       utils.Value(request.Body.Changes),
		Verdict:       utils.TrimSpace(request.Body.Verdict),
		SourceURL:     strings.TrimSpace(request.Body.SourceUrl),
		SourceName:    utils.TrimSpace(request.Body.SourceName),
	})
	if err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     "model_release.created",
		TargetType: "model_release",
		TargetID:   release.ID,
		Metadata: map[string]any{
			"vendor":  release.Vendor,
			"model":   release.Model,
			"version": release.Version,
			"slug":    release.Slug,
		},
	})

	return api.ChangelogNewPost201JSONResponse{Success: true, Data: api.ReleaseData{Release: newRelease(release)}}, nil
}
