package commands

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	changelogrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/changelog"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/changelog"
)

const applyFlag = "--apply"

//go:embed changelog_releases.json
var changelogReleases []byte

type seedRelease struct {
	Vendor        string    `json:"vendor"`
	Model         string    `json:"model"`
	Version       string    `json:"version"`
	ReleasedAt    time.Time `json:"releasedAt"`
	ContextTokens *int      `json:"contextTokens"`
	PriceIn       *float64  `json:"priceIn"`
	PriceOut      *float64  `json:"priceOut"`
	Changes       []string  `json:"changes"`
	Verdict       *string   `json:"verdict"`
	SourceURL     string    `json:"sourceUrl"`
	SourceName    *string   `json:"sourceName"`
}

// seedChangelog adds the releases that the changelog does not have. It never changes the existing ones,
// so a deploy may run it every time. Without --apply it only shows what it would add.
func seedChangelog(ctx context.Context, env Env) error {
	known, err := readSeedReleases()
	if err != nil {
		return err
	}

	service := changelog.New(changelogrepo.New(env.BlogDB))

	missing, err := service.FindMissing(ctx, known)
	if err != nil {
		return err
	}

	var report strings.Builder

	fmt.Fprintf(&report, "Known releases: %d, missing in the database: %d\n", len(known), len(missing))

	apply := slices.Contains(env.Args, applyFlag)

	for _, release := range missing {
		if apply {
			if _, err = service.CreateRelease(ctx, release); err != nil {
				return fmt.Errorf("add %s %s: %w", release.Vendor, release.Model, err)
			}
		}

		fmt.Fprintf(&report, "  %s  %s %s %s\n", release.ReleasedAt.Format(time.DateOnly), release.Vendor, release.Model, release.Version)
	}

	if apply {
		fmt.Fprintf(&report, "Added: %d\n", len(missing))
	} else if len(missing) > 0 {
		fmt.Fprintf(&report, "Nothing is written. Run with %s to add them.\n", applyFlag)
	}

	_, err = io.WriteString(env.Out, report.String())

	return err
}

func readSeedReleases() ([]entities.ModelRelease, error) {
	var list []seedRelease

	if err := json.Unmarshal(changelogReleases, &list); err != nil {
		return nil, fmt.Errorf("read changelog releases: %w", err)
	}

	releases := make([]entities.ModelRelease, 0, len(list))

	for _, item := range list {
		releases = append(releases, entities.ModelRelease{
			Vendor:        item.Vendor,
			Model:         item.Model,
			Version:       item.Version,
			ReleasedAt:    item.ReleasedAt,
			ContextTokens: item.ContextTokens,
			PriceIn:       item.PriceIn,
			PriceOut:      item.PriceOut,
			Changes:       item.Changes,
			Verdict:       item.Verdict,
			SourceURL:     item.SourceURL,
			SourceName:    item.SourceName,
		})
	}

	return releases, nil
}
