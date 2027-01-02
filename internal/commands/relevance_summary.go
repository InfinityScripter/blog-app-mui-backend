package commands

import (
	"context"
	_ "embed"
	"flag"
	"math"
	"text/template"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/relevance"
)

const (
	defaultSummaryDays  = 14
	defaultSummaryLimit = 30
)

//go:embed relevance_summary.tmpl
var relevanceReport string

type relevanceData struct {
	Days    int
	Limit   int
	Counts  relevance.Counts
	Total   int
	Stages  []relevance.Stage
	Dropped []relevance.Dropped
}

// Share returns the part of all decisions in percent.
func (d relevanceData) Share(part int) int {
	return int(math.Round(float64(part) / float64(d.Total) * 100))
}

// relevanceSummary helps to decide whether the filter of the news bot may drop news for real. It only reads.
func relevanceSummary(ctx context.Context, env Env) error {
	var data relevanceData

	flags := flag.NewFlagSet("relevance-summary", flag.ContinueOnError)
	flags.SetOutput(env.Out)
	flags.IntVar(&data.Days, "days", defaultSummaryDays, "look at decisions of the last N days")
	flags.IntVar(&data.Limit, "limit", defaultSummaryLimit, "print N dropped titles")

	if err := flags.Parse(env.Args); err != nil {
		return err
	}

	report, err := template.New("relevance-summary").Parse(relevanceReport)
	if err != nil {
		return err
	}

	repository := relevance.New(env.BlogDB)

	if data.Counts, err = repository.CountDecisions(ctx, data.Days); err != nil {
		return err
	}

	if data.Stages, err = repository.CountStages(ctx, data.Days); err != nil {
		return err
	}

	if data.Dropped, err = repository.GetDropped(ctx, data.Days, data.Limit); err != nil {
		return err
	}

	data.Total = data.Counts.Kept + data.Counts.ShadowDropped + data.Counts.Dropped

	return report.Execute(env.Out, data)
}
