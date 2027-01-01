package changelog

import (
	"context"
	"strings"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/changelog"
	changelogservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/changelog"
)

// ChangelogSlugGetHandler shows one release.
type ChangelogSlugGetHandler struct {
	changelogService changelogservice.Service
}

// NewChangelogSlugGetHandler creates the handler.
func NewChangelogSlugGetHandler(changelogService changelogservice.Service) *ChangelogSlugGetHandler {
	return &ChangelogSlugGetHandler{changelogService: changelogService}
}

// Process handles GET /api/changelog/{slug}.
func (h *ChangelogSlugGetHandler) Process(
	ctx context.Context,
	request api.ChangelogSlugGetRequestObject,
) (api.ChangelogSlugGetResponseObject, error) {
	release, err := h.changelogService.GetRelease(ctx, strings.TrimSpace(request.Slug))
	if err != nil {
		return nil, err
	}

	return api.ChangelogSlugGet200JSONResponse{Success: true, Data: api.ReleaseData{Release: newRelease(release)}}, nil
}
