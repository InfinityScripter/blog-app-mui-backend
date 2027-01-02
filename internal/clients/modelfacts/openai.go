package modelfacts

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/rest"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const (
	openAIVendor  = "OpenAI"
	openAIPricing = "https://developers.openai.com/api/docs/pricing"
	openAIModels  = "https://developers.openai.com/api/docs/models/"
	// openAIPages limits requests: the context is on a separate page of each model.
	openAIPages = 3
)

var (
	openAIHeading = regexp.MustCompile(`(?m)^### Standard pricing data$`)
	openAITable   = regexp.MustCompile(`^\| Model \| (Short context input \| Short context output|Input \| Output) \|`)
	openAIModel   = regexp.MustCompile(`^gpt-[a-z0-9.-]+$`)
	openAIContext = regexp.MustCompile(`(?m)^- ([\d,]+) context window$`)
	headingStart  = regexp.MustCompile(`(?m)^#`)
	emptyLine     = regexp.MustCompile(`\n\s*\n`)
)

type openAI struct {
	http *rest.Client
}

// NewOpenAI reads the price list and the pages of the newest large models.
func NewOpenAI(baseURL string) Source {
	return &openAI{http: newClient("openai documents", baseURL)}
}

func (s *openAI) Name() string { return openAIVendor }

func (s *openAI) URL() string { return openAIPricing }

func (s *openAI) Get(ctx context.Context, samples []entities.BenchmarkSample) (map[string]Facts, error) {
	document, err := getDocument(ctx, s.http, "/api/docs/pricing.md")
	if err != nil {
		return nil, err
	}

	facts, ids := parseOpenAI(document)

	for _, key := range newestLarge(samples, facts) {
		// Prices are useful without the context, so a broken page of a model is not a failure.
		if page, err := getDocument(ctx, s.http, "/api/docs/models/"+ids[key]+".md"); err == nil {
			fact := facts[key]
			fact.setOpenAIContext(page, ids[key])
			facts[key] = fact
		}
	}

	return facts, nil
}

func newestLarge(samples []entities.BenchmarkSample, facts map[string]Facts) []string {
	var large []entities.BenchmarkSample

	for _, sample := range samples {
		if _, ok := facts[sample.Key()]; ok && sample.Tier == entities.TierLarge {
			large = append(large, sample)
		}
	}

	slices.SortStableFunc(large, func(a, b entities.BenchmarkSample) int { return strings.Compare(b.Released, a.Released) })

	keys := make([]string, 0, openAIPages)
	for _, sample := range large[:min(openAIPages, len(large))] {
		keys = append(keys, sample.Key())
	}

	return keys
}

func (f *Facts) setOpenAIContext(page, id string) {
	match := openAIContext.FindStringSubmatch(page)
	if match == nil || !strings.Contains(page, "Model ID: `"+id+"`") {
		return
	}

	size, err := strconv.ParseFloat(strings.ReplaceAll(match[1], ",", ""), 64)
	if err == nil && size > 0 && size <= maxContext {
		f.Context, f.ContextSource = &size, openAIModels+id
	}
}

// parseOpenAI returns prices and names of models in the API by key. Only the standard price list counts:
// the page also has batch and fast ones.
func parseOpenAI(document string) (facts map[string]Facts, ids map[string]string) {
	facts, ids = map[string]Facts{}, map[string]string{}

	parts := openAIHeading.Split(document, 2)
	if len(parts) < 2 {
		return facts, ids
	}

	standard := headingStart.Split(parts[1], 2)[0]

	for _, table := range emptyLine.Split(standard, -1) {
		table = strings.TrimSpace(table)
		if !openAITable.MatchString(table) {
			continue
		}

		for row := range strings.SplitSeq(table, "\n") {
			columns := cells(row)
			if len(columns) < 3 || !openAIModel.MatchString(columns[0]) {
				continue
			}

			var fact Facts

			fact.setPrices(columns[1], columns[2], openAIPricing)

			if fact.PricingSource != "" {
				key := entities.ModelKey(openAIVendor, columns[0])
				facts[key], ids[key] = fact, columns[0]
			}
		}
	}

	return facts, ids
}
