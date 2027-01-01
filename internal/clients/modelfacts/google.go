package modelfacts

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/rest"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const (
	googleVendor  = "Google"
	googlePricing = "https://aistudio.google.com/docs/pricing"
	googleModels  = "https://aistudio.google.com/docs/models"
	googleTariff  = "Paid Tier, per 1M tokens in USD"
)

var (
	googleWindow   = regexp.MustCompile(`\*Model code\* \*\*(gemini-[\w.-]+)\*\*\s*\*\s+\*Context\* \*\*([^*]+)\*\*`)
	googleSection  = regexp.MustCompile(`(?m)^## `)
	googleModel    = regexp.MustCompile(`^Gemini [^{\n]+\{#(gemini-[\w.-]+)\}`)
	googleStandard = regexp.MustCompile(`(?ms)^Standard\s+<table>(.*?)</table>`)
	googleOld      = regexp.MustCompile(`(?i)\bdeprecated\b|automatically route to`)
	googleOutput   = regexp.MustCompile(`^Output price( \(including thinking tokens\))?$`)
	tableRow       = regexp.MustCompile(`(?s)<tr>(.*?)</tr>`)
	tableCell      = regexp.MustCompile(`(?s)<t[hd]>(.*?)</t[hd]>`)
)

type google struct {
	http *rest.Client
}

// NewGoogle reads the price list and the list of Gemini models.
func NewGoogle(baseURL string) Source {
	return &google{http: newClient("google documents", baseURL)}
}

func (s *google) Name() string { return googleVendor }

func (s *google) URL() string { return googlePricing }

func (s *google) Get(ctx context.Context, _ []entities.BenchmarkSample) (map[string]Facts, error) {
	pricing, pricingErr := getDocument(ctx, s.http, "/docs/pricing")
	models, modelsErr := getDocument(ctx, s.http, "/docs/models")

	// One page is enough: prices and context do not depend on each other.
	if pricingErr != nil && modelsErr != nil {
		return nil, errors.Join(pricingErr, modelsErr)
	}

	return parseGoogle(pricing, models), nil
}

func parseGoogle(pricing, models string) map[string]Facts {
	facts := map[string]Facts{}

	for _, match := range googleWindow.FindAllStringSubmatch(models, -1) {
		var fact Facts

		fact.setContext(match[2], googleModels)

		if fact.ContextSource != "" {
			facts[entities.ModelKey(googleVendor, match[1])] = fact
		}
	}

	for _, section := range googleSection.Split(pricing, -1) {
		name := googleModel.FindStringSubmatch(section)
		table := googleStandard.FindStringSubmatch(section)
		about, _, _ := strings.Cut(section, "<table>")

		if name == nil || table == nil || googleOld.MatchString(about) {
			continue
		}

		input, output := googlePrices(table[1])
		key := entities.ModelKey(googleVendor, name[1])
		fact := facts[key]
		fact.setPrices(input, output, googlePricing)

		if fact.PricingSource != "" {
			facts[key] = fact
		}
	}

	return facts
}

// googlePrices returns empty texts when the table does not look as expected.
func googlePrices(table string) (input, output string) {
	rows := tableRow.FindAllStringSubmatch(table, 3)
	columns := make([][]string, 0, len(rows))

	for _, row := range rows {
		var values []string
		for _, cell := range tableCell.FindAllStringSubmatch(row[1], -1) {
			values = append(values, strings.TrimSpace(cell[1]))
		}

		if len(values) < 3 {
			return "", ""
		}

		columns = append(columns, values)
	}

	if len(columns) < 3 || columns[0][2] != googleTariff ||
		columns[1][0] != "Input price" || !googleOutput.MatchString(columns[2][0]) {
		return "", ""
	}

	return columns[1][2], columns[2][2]
}
