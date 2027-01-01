package finance

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// PersonalRules classify operations by names of people. The names are personal data and this code is public,
// so they come from the environment.
type PersonalRules struct {
	// Own matches transfers between accounts of the owner.
	Own struct {
		Descriptions []string `json:"descriptions"`
		Parts        []string `json:"parts"`
	} `json:"own"`
	// Payers are people whose transfers are income.
	Payers []PayerRule `json:"payers"`
	// TransferBuckets gives a bucket of its own to transfers with this description.
	TransferBuckets map[string]string `json:"transferBuckets"`
	Merchants       []MerchantRule    `json:"merchants"`

	// configured is false when nobody gave the rules. Rules without entries are a decision, missing ones are a mistake.
	configured bool
}

// PayerRule finds a payer by a part of the description. Without a source the common rules choose it.
type PayerRule struct {
	Part   string `json:"part"`
	Source string `json:"source"`
}

func (r PayerRule) matches(description string) bool {
	return strings.Contains(strings.ToLower(description), strings.ToLower(r.Part))
}

// MerchantRule gives a readable name to a merchant. Without a bucket the common rules choose it.
type MerchantRule struct {
	Part   string `json:"part"`
	Name   string `json:"name"`
	Bucket string `json:"bucket"`
}

// ParsePersonalRules reads the rules from JSON. An empty text means that the rules are not configured, {} means no rules.
func ParsePersonalRules(text string) (PersonalRules, error) {
	var rules PersonalRules

	if text == "" {
		return rules, nil
	}

	if err := json.Unmarshal([]byte(text), &rules, json.RejectUnknownMembers(true)); err != nil {
		// The error repeats names from the text, and a deploy prints it to a public log. The place is enough to find a mistake.
		return rules, fmt.Errorf("finance: parse personal rules: a mistake near character %d", mistakePosition(text, err))
	}

	rules.configured = true

	return rules, rules.validate()
}

func mistakePosition(text string, err error) int {
	var offset int64

	if syntactic, ok := errors.AsType[*jsontext.SyntacticError](err); ok {
		offset = syntactic.ByteOffset
	}

	if semantic, ok := errors.AsType[*json.SemanticError](err); ok {
		offset = semantic.ByteOffset
	}

	return utf8.RuneCountInString(text[:offset])
}

// IsConfigured is false when the environment does not have the rules.
func (r PersonalRules) IsConfigured() bool { return r.configured }

func (r PersonalRules) validate() error {
	required := slices.Concat(r.Own.Descriptions, r.Own.Parts)
	labels := make([]string, 0, len(r.Payers)+len(r.Merchants)+len(r.TransferBuckets))

	for _, rule := range r.Payers {
		required = append(required, rule.Part)
		labels = append(labels, rule.Source)
	}

	for _, rule := range r.Merchants {
		required = append(required, rule.Part, rule.Name)
		labels = append(labels, rule.Bucket)
	}

	for description, bucket := range r.TransferBuckets {
		required = append(required, description, bucket)
		labels = append(labels, bucket)
	}

	// Almost every description contains an empty part or a space.
	if slices.ContainsFunc(required, func(text string) bool { return strings.TrimSpace(text) == "" }) {
		return errors.New("finance: a personal rule has an empty text")
	}

	// The API trims the name of a bucket or of a source in a request, so it would never find such a label.
	if slices.ContainsFunc(labels, func(label string) bool { return strings.TrimSpace(label) != label }) {
		return errors.New("finance: a personal rule has spaces around a bucket or a source")
	}

	return nil
}
