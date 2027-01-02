package modelfacts

import (
	"context"
	"regexp"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/rest"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const (
	anthropicVendor   = "Anthropic"
	anthropicOverview = "https://platform.claude.com/docs/en/models/overview"
	anthropicHeader   = "| Model | Capabilities: Context window | Capabilities: Max output | Base tokens: Input | Base tokens: Output |"
	anthropicUnit     = " / MTok"
)

var anthropicModel = regexp.MustCompile(`^\[(Claude [^\]]+)\]\(`)

type anthropic struct {
	http *rest.Client
}

// NewAnthropic reads the overview of Claude models.
func NewAnthropic(baseURL string) Source {
	return &anthropic{http: newClient("anthropic documents", baseURL)}
}

func (s *anthropic) Name() string { return anthropicVendor }

func (s *anthropic) URL() string { return anthropicOverview }

func (s *anthropic) Get(ctx context.Context, _ []entities.BenchmarkSample) (map[string]Facts, error) {
	document, err := getDocument(ctx, s.http, "/docs/en/models/overview.md")
	if err != nil {
		return nil, err
	}

	return parseAnthropic(document), nil
}

func parseAnthropic(document string) map[string]Facts {
	facts := map[string]Facts{}

	_, rest, _ := strings.Cut(document, anthropicHeader)
	table := emptyLine.Split(strings.TrimSpace(rest), 2)[0]

	for row := range strings.SplitSeq(table, "\n") {
		columns := cells(row)
		if len(columns) < 5 {
			continue
		}

		name := anthropicModel.FindStringSubmatch(columns[0])
		input, isInput := strings.CutSuffix(columns[3], anthropicUnit)
		output, isOutput := strings.CutSuffix(columns[4], anthropicUnit)

		if name == nil || !isInput || !isOutput {
			continue
		}

		var fact Facts

		fact.setPrices(input, output, anthropicOverview)
		fact.setContext(columns[1], anthropicOverview)

		if fact.PricingSource != "" || fact.ContextSource != "" {
			facts[entities.ModelKey(anthropicVendor, name[1])] = fact
		}
	}

	return facts
}
