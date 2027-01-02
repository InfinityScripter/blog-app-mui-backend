// Package changelog answers requests about releases of language models.
package changelog

import (
	"context"
	"math"
	"strconv"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/changelog"
	changelogservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/changelog"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// maxWhole is the limit up to which float64 keeps every whole number.
const maxWhole = 1 << 53

// ChangelogListGetHandler lists releases.
type ChangelogListGetHandler struct {
	changelogService changelogservice.Service
}

// NewChangelogListGetHandler creates the handler.
func NewChangelogListGetHandler(changelogService changelogservice.Service) *ChangelogListGetHandler {
	return &ChangelogListGetHandler{changelogService: changelogService}
}

// Process handles GET /api/changelog/list.
func (h *ChangelogListGetHandler) Process(
	ctx context.Context,
	request api.ChangelogListGetRequestObject,
) (api.ChangelogListGetResponseObject, error) {
	limit, err := readWhole("limit", request.Params.Limit)
	if err != nil {
		return nil, err
	}

	offset, err := readWhole("offset", request.Params.Offset)
	if err != nil {
		return nil, err
	}

	releases, total, err := h.changelogService.GetReleases(ctx, entities.ModelReleaseFilter{
		Vendor: strings.TrimSpace(utils.Value(request.Params.Vendor)),
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}

	list := make([]api.Release, 0, len(releases))
	for _, release := range releases {
		list = append(list, newRelease(release))
	}

	return api.ChangelogListGet200JSONResponse{Releases: list, Total: total}, nil
}

// readWhole returns 0 for an absent or empty value. It accepts every form of a JSON number, for example 5.0 or 1e1.
func readWhole(name string, value *string) (int, error) {
	text := strings.TrimSpace(utils.Value(value))
	if text == "" {
		return 0, nil
	}

	number, err := strconv.ParseFloat(text, 64)
	if err != nil || number != math.Trunc(number) || math.Abs(number) > maxWhole {
		return 0, apperr.BadRequest(name + ": must be a whole number")
	}

	return int(number), nil
}

func newRelease(release entities.ModelRelease) api.Release {
	return api.Release{
		Id:            release.ID,
		Slug:          release.Slug,
		Vendor:        release.Vendor,
		Model:         release.Model,
		Version:       release.Version,
		ReleasedAt:    timestamp.New(release.ReleasedAt),
		ContextTokens: release.ContextTokens,
		PriceIn:       release.PriceIn,
		PriceOut:      release.PriceOut,
		Changes:       release.Changes,
		Verdict:       release.Verdict,
		SourceUrl:     release.SourceURL,
		SourceName:    release.SourceName,
		CreatedAt:     timestamp.New(release.CreatedAt),
		UpdatedAt:     timestamp.New(release.UpdatedAt),
	}
}
