package measurements

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const (
	maxRows     = 10_000
	maxTextSize = 160
	maxScore    = 100
)

var (
	hashPattern   = regexp.MustCompile(`^[a-f0-9]{64}$`)
	familyPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
)

// Bundle is what the source publishes.
type Bundle struct {
	FetchedAt  time.Time
	SourceHash string
	Rows       []Row
	// Tiers has the size class of the families that the source describes.
	Tiers map[string]entities.Tier
	// Notable are families that the source shows by default, but without a size class.
	Notable map[string]bool
}

// Row is one model in one mode. A nil value means that the source has no result.
type Row struct {
	Family      string
	Name        string
	Lab         string
	Released    string
	Open        bool
	Effort      string
	Context     *float64
	InputPrice  *float64
	OutputPrice *float64
	General     Metrics
	// Code is nil when the model was not measured on programming.
	Code *Metrics
}

// Metrics are the results of one group of tests.
type Metrics struct {
	Score       *float64
	Tokens      *float64
	TotalTokens *float64
	Cost        *float64
	TotalCost   *float64
	Seconds     *float64
}

// number tells null, which means "no result", from a missing key, which means that the source changed its format.
type number struct {
	value   *float64
	present bool
}

// UnmarshalJSON implements json.Unmarshaler.
func (n *number) UnmarshalJSON(data []byte) error {
	n.present = true

	return json.Unmarshal(data, &n.value)
}

type rawMetrics struct {
	Intelligence number `json:"intelligence"`
	Tokens       number `json:"tokens"`
	TokensTotal  number `json:"tokensTotal"`
	Cost         number `json:"cost"`
	CostTotal    number `json:"costTotal"`
	Time         number `json:"time"`
}

type rawRow struct {
	rawMetrics

	Family      string          `json:"family"`
	Name        string          `json:"name"`
	LabName     string          `json:"labName"`
	Released    string          `json:"released"`
	Open        *bool           `json:"open"`
	EffortLabel string          `json:"effortLabel"`
	Context     number          `json:"context"`
	InputPrice  number          `json:"inputPrice"`
	OutputPrice number          `json:"outputPrice"`
	Code        json.RawMessage `json:"code"`
}

type rawData struct {
	FetchedAt  time.Time `json:"fetchedAt"`
	SourceHash string    `json:"sourceHash"`
	Models     []rawRow  `json:"models"`
}

// parseBundle reads the script of the source. One wrong row refuses everything: it means that the format changed.
func parseBundle(script []byte) (Bundle, error) {
	values, err := readLiterals(script)
	if err != nil {
		return Bundle{}, err
	}

	data, err := convert[rawData](values.data)
	if err != nil {
		return Bundle{}, fmt.Errorf("read the measurements: %w", err)
	}

	if data.FetchedAt.IsZero() || !hashPattern.MatchString(data.SourceHash) || len(data.Models) == 0 || len(data.Models) > maxRows {
		return Bundle{}, errors.New("the measurements have no date, hash or rows")
	}

	bundle := Bundle{FetchedAt: data.FetchedAt, SourceHash: data.SourceHash}

	if bundle.Tiers, err = readTiers(values.tiers); err != nil {
		return Bundle{}, err
	}

	if bundle.Notable, err = readNotable(values.notable); err != nil {
		return Bundle{}, err
	}

	for _, raw := range data.Models {
		if !raw.Intelligence.present || raw.Code == nil {
			return Bundle{}, fmt.Errorf("row %q: no results", raw.Family)
		}

		code := string(raw.Code)
		if raw.Intelligence.value == nil && code == "null" {
			continue
		}

		row, err := readRow(raw)
		if err != nil {
			return Bundle{}, fmt.Errorf("row %q: %w", raw.Family, err)
		}

		bundle.Rows = append(bundle.Rows, row)
	}

	return bundle, nil
}

func readRow(raw rawRow) (Row, error) {
	row := Row{
		Family:   raw.Family,
		Name:     strings.TrimSpace(raw.Name),
		Lab:      strings.TrimSpace(raw.LabName),
		Released: raw.Released,
		Effort:   strings.TrimSpace(raw.EffortLabel),
	}

	if len(row.Family) > maxTextSize || !familyPattern.MatchString(row.Family) {
		return row, errors.New("wrong family")
	}

	if !isText(row.Name) || !isText(row.Lab) || !isText(row.Effort) {
		return row, errors.New("wrong name, lab or effort")
	}

	if _, err := time.Parse(time.DateOnly, row.Released); err != nil {
		return row, fmt.Errorf("wrong release date: %w", err)
	}

	if raw.Open == nil {
		return row, errors.New("no mark of open weights")
	}

	row.Open = *raw.Open

	if !raw.Context.isPositive() || !raw.InputPrice.isPrice() || !raw.OutputPrice.isPrice() {
		return row, errors.New("wrong context or price")
	}

	row.Context, row.InputPrice, row.OutputPrice = raw.Context.value, raw.InputPrice.value, raw.OutputPrice.value

	var err error
	if row.General, err = readMetrics(raw.rawMetrics); err != nil {
		return row, err
	}

	if string(raw.Code) == "null" {
		return row, nil
	}

	var code rawMetrics
	if err = json.Unmarshal(raw.Code, &code); err != nil {
		return row, err
	}

	metrics, err := readMetrics(code)
	row.Code = &metrics

	return row, err
}

func readMetrics(raw rawMetrics) (Metrics, error) {
	metrics := Metrics{
		Score:       raw.Intelligence.value,
		Tokens:      raw.Tokens.value,
		TotalTokens: raw.TokensTotal.value,
		Cost:        raw.Cost.value,
		TotalCost:   raw.CostTotal.value,
		Seconds:     raw.Time.value,
	}

	score := raw.Intelligence
	if !score.isPrice() || score.value != nil && *score.value > maxScore {
		return metrics, errors.New("wrong score")
	}

	if !raw.Tokens.isPositive() || !raw.TokensTotal.isPositive() || !raw.Time.isPositive() {
		return metrics, errors.New("wrong tokens or time")
	}

	if !raw.Cost.isPrice() || !raw.CostTotal.isPrice() {
		return metrics, errors.New("wrong cost")
	}

	return metrics, nil
}

// isPositive accepts null and a number above zero.
func (n number) isPositive() bool {
	return n.present && (n.value == nil || *n.value > 0)
}

// isPrice accepts null, zero and a number above zero.
func (n number) isPrice() bool {
	return n.present && (n.value == nil || *n.value >= 0)
}

func isText(text string) bool {
	return text != "" && utf8.RuneCountInString(text) <= maxTextSize
}

func readTiers(value any) (map[string]entities.Tier, error) {
	table, err := convert[map[string]struct {
		Tier entities.Tier `json:"tier"`
	}](value)
	if err != nil {
		return nil, fmt.Errorf("read size classes: %w", err)
	}

	tiers := make(map[string]entities.Tier, len(table))

	for family, item := range table {
		switch item.Tier {
		case entities.TierLarge, entities.TierMedium, entities.TierSmall, entities.TierNotable, entities.TierOther:
			tiers[family] = item.Tier
		default:
			return nil, fmt.Errorf("family %q has an unknown size class %q", family, item.Tier)
		}
	}

	return tiers, nil
}

func readNotable(value any) (map[string]bool, error) {
	table, err := convert[map[string]struct{}](value)
	if err != nil {
		return nil, fmt.Errorf("read notable families: %w", err)
	}

	notable := make(map[string]bool, len(table))
	for family := range table {
		notable[family] = true
	}

	return notable, nil
}

// convert checks the types of plain values by means of encoding/json.
func convert[T any](value any) (T, error) {
	var result T

	data, err := json.Marshal(value)
	if err != nil {
		return result, err
	}

	err = json.Unmarshal(data, &result)

	return result, err
}
