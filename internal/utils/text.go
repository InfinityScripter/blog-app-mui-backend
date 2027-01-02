package utils

import (
	"regexp"
	"strings"
)

var notSlugSymbols = regexp.MustCompile(`[^a-z0-9]+`)

// Slugify makes a part of an address: "GPT-4o mini" is "gpt-4o-mini". Only Latin letters and digits stay.
func Slugify(text string) string {
	return strings.Trim(notSlugSymbols.ReplaceAllString(strings.ToLower(text), "-"), "-")
}

// TrimSpace removes spaces around an optional text.
func TrimSpace(text *string) *string {
	if text == nil {
		return nil
	}

	return new(strings.TrimSpace(*text))
}
