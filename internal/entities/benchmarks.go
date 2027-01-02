package entities

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

// Effort is the reasoning mode in which a model was measured.
type Effort string

// EffortDefault is the mode of a model without a choice of modes.
const EffortDefault Effort = "Default"

// AllEfforts returns the known modes from the weakest to the strongest.
func AllEfforts() []Effort {
	return []Effort{EffortDefault, "Non-reasoning", "low", "medium", "high", "xhigh", "max", "persistent"}
}

// Tier is the size class of a model.
type Tier string

// Size classes of the source of measurements.
const (
	TierLarge   Tier = "Large"
	TierMedium  Tier = "Medium"
	TierSmall   Tier = "Small"
	TierNotable Tier = "Notable"
	TierOther   Tier = "Other"
)

// Reading is one measurement. In JSON it is an array of six numbers in the order of the fields.
type Reading struct {
	Score       float64
	Tokens      float64
	TotalTokens float64
	Cost        *float64
	TotalCost   *float64
	Seconds     *float64
}

// MarshalJSON implements json.Marshaler.
func (r Reading) MarshalJSON() ([]byte, error) {
	return json.Marshal([]*float64{&r.Score, &r.Tokens, &r.TotalTokens, r.Cost, r.TotalCost, r.Seconds})
}

// UnmarshalJSON implements json.Unmarshaler.
func (r *Reading) UnmarshalJSON(data []byte) error {
	var values []*float64
	if err := json.Unmarshal(data, &values); err != nil {
		return err
	}

	if len(values) != 6 || values[0] == nil || values[1] == nil || values[2] == nil {
		return errors.New("a reading needs six values, the first three are numbers")
	}

	*r = Reading{
		Score: *values[0], Tokens: *values[1], TotalTokens: *values[2],
		Cost: values[3], TotalCost: values[4], Seconds: values[5],
	}

	return nil
}

// Readings are measurements of one model by mode.
type Readings map[Effort]Reading

// BenchmarkAnalysis is a result of a separate index. Its versions are not comparable with each other.
type BenchmarkAnalysis struct {
	Version float64  `json:"version"`
	Effort  Effort   `json:"effort"`
	Score   float64  `json:"score"`
	Cost    *float64 `json:"cost"`
}

// BenchmarkSample is one model family with its measurements. Released, PricingDate and the values of FullAsOf are
// days like 2026-12-11.
type BenchmarkSample struct {
	Name          string              `json:"name"`
	Slug          string              `json:"slug"`
	Vendor        string              `json:"vendor"`
	Released      string              `json:"released"`
	Open          bool                `json:"open"`
	Context       *float64            `json:"context"`
	InputPrice    *float64            `json:"inputPrice"`
	OutputPrice   *float64            `json:"outputPrice"`
	Tier          Tier                `json:"tier"`
	Analysis      []BenchmarkAnalysis `json:"analysis,omitempty"`
	PricingSource string              `json:"pricingSource,omitempty"`
	ContextSource string              `json:"contextSource,omitempty"`
	MetricsSource string              `json:"metricsSource,omitempty"`
	PricingDate   string              `json:"pricingDate,omitempty"`
	// Full has general measurements, Code has measurements of programming.
	Full Readings `json:"full"`
	// FullAsOf has the day of general measurements that the last run of the source did not repeat.
	FullAsOf map[Effort]string `json:"fullAsOf,omitempty"`
	Code     Readings          `json:"code"`
}

// Key identifies the model in every source.
func (s BenchmarkSample) Key() string {
	return ModelKey(s.Vendor, s.Name)
}

// Suite is a group of measurements.
type Suite string

// Groups of measurements.
const (
	SuiteFull Suite = "full"
	SuiteCode Suite = "code"
)

// Readings returns the measurements of one group.
func (s BenchmarkSample) Readings(suite Suite) Readings {
	if suite == SuiteCode {
		return s.Code
	}

	return s.Full
}

// BenchmarkTrend is the state of a model on a day when something changed.
type BenchmarkTrend struct {
	Date        string   `json:"date"`
	Slug        string   `json:"slug"`
	Score       float64  `json:"score"`
	Cost        *float64 `json:"cost"`
	CodeCost    *float64 `json:"codeCost"`
	InputPrice  *float64 `json:"inputPrice"`
	OutputPrice *float64 `json:"outputPrice"`
	// Removed means that the source stopped to list the model on this day.
	Removed bool `json:"removed,omitempty"`
}

// BenchmarkChange is one event for the list of updates.
type BenchmarkChange struct {
	Date timestamp.Timestamp `json:"date"`
	Name string              `json:"name"`
	Slug string              `json:"slug"`
	// Metric is score, cost, inputPrice, outputPrice, added or mode.
	Metric string   `json:"metric"`
	Suite  Suite    `json:"suite,omitempty"`
	Effort Effort   `json:"effort,omitempty"`
	Before *float64 `json:"before,omitempty"`
	After  *float64 `json:"after,omitempty"`
}

// BenchmarkSnapshot is everything that the comparison page shows. The database and the API have the same JSON.
type BenchmarkSnapshot struct {
	FetchedAt   timestamp.Timestamp  `json:"fetchedAt"`
	SourceHash  string               `json:"sourceHash"`
	ObservedAt  *timestamp.Timestamp `json:"observedAt,omitempty"`
	PublishedAt *timestamp.Timestamp `json:"publishedAt,omitempty"`
	Samples     []BenchmarkSample    `json:"samples"`
	// Supplements are released models without measurements, but with an official price or context.
	Supplements []BenchmarkSample `json:"supplements,omitempty"`
	// FeaturedKeys are the keys of the newest flagships.
	FeaturedKeys []string `json:"featuredKeys,omitzero"`
	// RetiredKeys keep the model of a slug that left the source: old links must not open another model.
	RetiredKeys map[string]string `json:"retiredKeys,omitzero"`
	Trends      []BenchmarkTrend  `json:"trends,omitzero"`
	History     []BenchmarkChange `json:"history,omitzero"`
}

// Observed is the moment of the check that made the snapshot. An imported one may have only the time of the source.
func (s BenchmarkSnapshot) Observed() timestamp.Timestamp {
	if s.ObservedAt != nil {
		return *s.ObservedAt
	}

	return s.FetchedAt
}

// CatalogModel is a model that the release feed or the timeline knows.
type CatalogModel struct {
	ID     string `db:"id"`
	Vendor string `db:"vendor"`
	Name   string `db:"name"`
	// Version is empty for the timeline.
	Version  string `db:"version"`
	Released string `db:"released"`
	Open     bool   `db:"open"`
}

// Key identifies the model in every source.
func (m CatalogModel) Key() string {
	return ModelKey(m.Vendor, m.Name)
}

// AttemptStatus is the result of one check of the sources.
type AttemptStatus string

// Results of a check.
const (
	AttemptChanged   AttemptStatus = "changed"
	AttemptUnchanged AttemptStatus = "unchanged"
	AttemptFailed    AttemptStatus = "failed"
)

// SourceState says whether a source answered.
type SourceState string

// States of a source.
const (
	SourceOK           SourceState = "ok"
	SourceError        SourceState = "error"
	SourceUnconfigured SourceState = "unconfigured"
)

// SourceStatus is the result of one source in a check.
type SourceStatus struct {
	Name   string      `json:"name"`
	URL    string      `json:"url"`
	Status SourceState `json:"status"`
	// Count is the number of models that the source has data for.
	Count  int    `json:"count"`
	Detail string `json:"detail,omitempty"`
}

// BenchmarkAttempt is one row of the journal.
type BenchmarkAttempt struct {
	CheckedAt       time.Time      `db:"checked_at"`
	Status          AttemptStatus  `db:"status"`
	Published       bool           `db:"published"`
	LastPublishedAt *time.Time     `db:"last_published_at"`
	FetchedAt       *time.Time     `db:"fetched_at"`
	Families        int            `db:"families"`
	Added           []string       `db:"added"`
	Sources         []SourceStatus `db:"sources"`
	Error           *string        `db:"error"`
	AlertedAt       *time.Time     `db:"alerted_at"`
}

var keySeparators = regexp.MustCompile(`[\s_-]+`)

// ModelKey is the vendor and the name without spaces, dashes and letter case. The site compares models the same way.
func ModelKey(vendor, name string) string {
	return squash(VendorName(vendor)) + ":" + squash(name)
}

// VendorName brings different names of one vendor together.
func VendorName(vendor string) string {
	switch squash(vendor) {
	case "google", "googledeepmind":
		return "Google"
	case "anthropic":
		return "Anthropic"
	case "openai":
		return "OpenAI"
	case "spacex", "spacexai":
		return "xAI"
	default:
		return vendor
	}
}

func squash(text string) string {
	return keySeparators.ReplaceAllString(strings.ToLower(text), "")
}
