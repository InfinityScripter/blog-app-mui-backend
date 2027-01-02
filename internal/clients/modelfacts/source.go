// Package modelfacts reads official prices and context windows from the pages of vendors, and results of a separate index.
package modelfacts

import (
	"context"
	"errors"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/rest"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const (
	timeout = 12 * time.Second
	// maxPrice and maxContext catch a page that was read wrong.
	maxPrice   = 1_000
	maxContext = 100_000_000
)

// ErrNotConfigured means that the source needs a key and there is none.
var ErrNotConfigured = errors.New("the source is not configured")

var (
	pricePattern  = regexp.MustCompile(`^\$(\d+(?:\.\d+)?)$`)
	windowPattern = regexp.MustCompile(`^(\d+(?:\.\d+)?)(M|K) tokens$`)
)

//go:generate go tool mockgen -source=source.go -destination=mocks/source.go -package=mocks

// Source knows something about models.
type Source interface {
	Name() string
	// URL is the page for people.
	URL() string
	// Get returns facts by entities.ModelKey. samples help a source to ask only about the models that we have.
	Get(ctx context.Context, samples []entities.BenchmarkSample) (map[string]Facts, error)
}

// Facts are the fields that a source replaces. Empty fields replace nothing.
type Facts struct {
	InputPrice    *float64
	OutputPrice   *float64
	PricingSource string
	Context       *float64
	ContextSource string
	Analysis      []entities.BenchmarkAnalysis
	MetricsSource string
}

// Apply writes the facts to the sample. Each value goes together with its source.
func (f Facts) Apply(sample *entities.BenchmarkSample) {
	if f.PricingSource != "" {
		sample.InputPrice, sample.OutputPrice, sample.PricingSource = f.InputPrice, f.OutputPrice, f.PricingSource
	}

	if f.ContextSource != "" {
		sample.Context, sample.ContextSource = f.Context, f.ContextSource
	}

	if f.MetricsSource != "" {
		sample.Analysis, sample.MetricsSource = f.Analysis, f.MetricsSource
	}
}

// setPrices accepts only a pair of fixed prices. "From $0.10" or "$3 or $6" is not a price that we can compare.
func (f *Facts) setPrices(input, output, source string) {
	inputPrice, outputPrice := readPrice(input), readPrice(output)
	if inputPrice != nil && outputPrice != nil {
		f.InputPrice, f.OutputPrice, f.PricingSource = inputPrice, outputPrice, source
	}
}

// setContext reads a text like "1M tokens".
func (f *Facts) setContext(text, source string) {
	match := windowPattern.FindStringSubmatch(text)
	if match == nil {
		return
	}

	size, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return
	}

	unit := 1_000.0
	if match[2] == "M" {
		unit = 1_000_000
	}

	if size = math.Round(size * unit); size > 0 && size <= maxContext {
		f.Context, f.ContextSource = &size, source
	}
}

func readPrice(text string) *float64 {
	match := pricePattern.FindStringSubmatch(text)
	if match == nil {
		return nil
	}

	price, err := strconv.ParseFloat(match[1], 64)
	if err != nil || price <= 0 || price > maxPrice {
		return nil
	}

	return &price
}

// cells splits a row of a Markdown table.
func cells(row string) []string {
	values := strings.Split(strings.Trim(strings.TrimSpace(row), "|"), "|")
	for i := range values {
		values[i] = strings.TrimSpace(values[i])
	}

	return values
}

func newClient(name, baseURL string) *rest.Client {
	return rest.New(name, baseURL, timeout).WithoutRedirects()
}

func getDocument(ctx context.Context, client *rest.Client, path string) (string, error) {
	response, err := client.Do(ctx, rest.Request{Path: path, Header: http.Header{"Accept": {"text/markdown"}}})
	if err != nil {
		return "", err
	}

	return string(response.Body), nil
}
