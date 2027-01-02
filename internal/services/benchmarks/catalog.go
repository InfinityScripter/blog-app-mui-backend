package benchmarks

import (
	"regexp"
	"strings"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

var (
	datedBrackets = regexp.MustCompile(`\s*\([^)]*\b20\d\d\b[^)]*\)`)
	datedVersion  = regexp.MustCompile(`^\(?\d{4}[-./]\d{1,2}`)
	notLatin      = regexp.MustCompile(`[^a-z0-9]+`)
	statusSuffix  = regexp.MustCompile(`(?i)\W+(ga|preview|alpha|beta|experimental)$`)
	statusLabel   = regexp.MustCompile(`(?i)^(ga|preview|thinking|alpha|beta|experimental)$`)
	digit         = regexp.MustCompile(`\d`)
)

// newCatalog gives every model its full name and leaves one row per model. The first row wins: it has the newest release.
func newCatalog(models []entities.CatalogModel) []entities.CatalogModel {
	catalog := make([]entities.CatalogModel, 0, len(models))
	positions := map[string]int{}

	for _, model := range models {
		if _, err := time.Parse(time.DateOnly, model.Released); err != nil {
			continue
		}

		model.Name = releaseName(model.Name, model.Version)

		if position, ok := positions[model.Key()]; ok {
			// The release feed does not know about open weights, the timeline does.
			catalog[position].Open = catalog[position].Open || model.Open

			continue
		}

		positions[model.Key()] = len(catalog)
		catalog = append(catalog, model)
	}

	return catalog
}

// releaseName joins the model and the version of a release. The feed fills them in different ways:
// "Grok-3" and "Grok 3 Beta", "Gemini 4" and "Neon", "Deep Think" and "(18 ноября 2025)", "GPT-5" and "2026-01-02".
func releaseName(model, version string) string {
	model = strings.TrimSpace(model)
	version = strings.TrimSpace(datedBrackets.ReplaceAllString(version, ""))

	name, fullName := latin(model), latin(version)
	if name != "" && fullName != name && strings.HasPrefix(fullName, name) {
		return statusSuffix.ReplaceAllString(version, "")
	}

	// "GPT-6" with the version "Sol / Terra / Luna" or "Preview" is still the family.
	isFamily := digit.MatchString(model) &&
		(statusLabel.MatchString(version) || !digit.MatchString(version) && strings.ContainsAny(version, "+/"))

	if version == "" || isFamily || datedVersion.MatchString(version) || strings.HasSuffix(name, fullName) {
		return model
	}

	return model + " " + version
}

func latin(text string) string {
	return notLatin.ReplaceAllString(strings.ToLower(text), "")
}

// waitingSamples are released models that the source has not measured yet.
func waitingSamples(samples []entities.BenchmarkSample, catalog []entities.CatalogModel) []entities.BenchmarkSample {
	measured := map[string]bool{}
	for _, sample := range samples {
		measured[sample.Key()] = true
	}

	var waiting []entities.BenchmarkSample

	for _, model := range catalog {
		if measured[model.Key()] {
			continue
		}

		waiting = append(waiting, entities.BenchmarkSample{
			Name:     model.Name,
			Slug:     "catalog-" + model.ID,
			Vendor:   model.Vendor,
			Released: model.Released,
			Open:     model.Open,
			Tier:     entities.TierOther,
			Full:     entities.Readings{},
			Code:     entities.Readings{},
		})
	}

	return waiting
}
