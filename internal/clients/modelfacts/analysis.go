package modelfacts

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/rest"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const (
	analysisPage     = "https://artificialanalysis.ai/leaderboards/models"
	maxAnalysisPages = 12
	maxAnalysisScore = 100
)

// The name of a measured model ends with the mode: "GPT-6.3 Astra (Max)".
var analysisMode = regexp.MustCompile(`^(.+?) \(([^()]+)\)$`)

type analysis struct {
	http   *rest.Client
	apiKey string
}

// NewAnalysis reads the free index of Artificial Analysis. Its numbers come from another set of tests than
// the measurements, so they stay in a separate field.
func NewAnalysis(baseURL, apiKey string) Source {
	return &analysis{http: newClient("artificial analysis", baseURL), apiKey: apiKey}
}

type analysisList struct {
	Version    float64 `json:"intelligence_index_version"`
	Pagination struct {
		Page       int  `json:"page"`
		TotalPages int  `json:"total_pages"`
		HasMore    bool `json:"has_more"`
	} `json:"pagination"`
	Data []json.RawMessage `json:"data"`
}

type analysisRow struct {
	Name    string `json:"name"`
	Creator struct {
		Name string `json:"name"`
	} `json:"model_creator"`
	Evaluations struct {
		Index *float64 `json:"artificial_analysis_intelligence_index"`
	} `json:"evaluations"`
	Cost struct {
		PerTask struct {
			Total *float64 `json:"total_cost"`
		} `json:"cost_per_task"`
	} `json:"artificial_analysis_intelligence_index_cost"`
}

func (s *analysis) Name() string { return "Artificial Analysis" }

func (s *analysis) URL() string { return analysisPage }

func (s *analysis) Get(ctx context.Context, _ []entities.BenchmarkSample) (map[string]Facts, error) {
	if s.apiKey == "" {
		return nil, ErrNotConfigured
	}

	first, err := s.getPage(ctx, 1)
	if err != nil {
		return nil, err
	}

	rows := first.Data

	for page := 2; page <= first.Pagination.TotalPages; page++ {
		next, err := s.getPage(ctx, page)
		if err != nil {
			return nil, err
		}

		// Results of two versions of the index must not mix.
		if next.Version != first.Version || next.Pagination.TotalPages != first.Pagination.TotalPages {
			return nil, errors.New("artificial analysis: the index changed between pages")
		}

		rows = append(rows, next.Data...)
	}

	return parseAnalysis(first.Version, rows), nil
}

func (s *analysis) getPage(ctx context.Context, page int) (analysisList, error) {
	list, err := rest.DoJSON[analysisList](ctx, s.http, rest.Request{
		Path:   "/api/v2/language/models/free",
		Query:  url.Values{"page": {strconv.Itoa(page)}},
		Header: http.Header{"x-api-key": {s.apiKey}},
	})
	if err != nil {
		return list, err
	}

	pages := list.Pagination
	if list.Version <= 0 || pages.Page != page || pages.TotalPages < page || pages.TotalPages > maxAnalysisPages ||
		pages.HasMore != (page < pages.TotalPages) {
		return list, errors.New("artificial analysis: wrong page")
	}

	return list, nil
}

func parseAnalysis(version float64, rows []json.RawMessage) map[string]Facts {
	facts, ambiguous := map[string]Facts{}, map[string]bool{}

	for _, raw := range rows {
		name, creator, result, ok := readAnalysisRow(raw)
		if !ok {
			continue
		}

		result.Version = version
		key := entities.ModelKey(creator, name)
		fact := facts[key]
		fact.MetricsSource = analysisPage

		if slices.ContainsFunc(fact.Analysis, func(known entities.BenchmarkAnalysis) bool { return known.Effort == result.Effort }) {
			ambiguous[key] = true
		}

		fact.Analysis = append(fact.Analysis, result)
		facts[key] = fact
	}

	for key, fact := range facts {
		if ambiguous[key] {
			delete(facts, key)

			continue
		}

		slices.SortFunc(fact.Analysis, func(a, b entities.BenchmarkAnalysis) int {
			return cmp.Compare(slices.Index(entities.AllEfforts(), a.Effort), slices.Index(entities.AllEfforts(), b.Effort))
		})
	}

	return facts
}

// readAnalysisRow skips rows without a result and rows in a mode that we do not know.
func readAnalysisRow(raw json.RawMessage) (name, creator string, result entities.BenchmarkAnalysis, ok bool) {
	var row analysisRow
	if err := json.Unmarshal(raw, &row); err != nil || row.Name == "" || row.Creator.Name == "" {
		return "", "", result, false
	}

	index, cost := row.Evaluations.Index, row.Cost.PerTask.Total
	if index == nil || *index < 0 || *index > maxAnalysisScore || cost != nil && *cost <= 0 {
		return "", "", result, false
	}

	result = entities.BenchmarkAnalysis{Effort: entities.EffortDefault, Score: *index, Cost: cost}

	match := analysisMode.FindStringSubmatch(row.Name)
	if match == nil {
		return row.Name, row.Creator.Name, result, true
	}

	efforts := entities.AllEfforts()
	position := slices.IndexFunc(efforts, func(effort entities.Effort) bool { return strings.EqualFold(string(effort), match[2]) })

	if position < 0 {
		return "", "", result, false
	}

	result.Effort = efforts[position]

	return match[1], row.Creator.Name, result, true
}
