package entities

import (
	"slices"
)

// Lang is a language of the public site.
type Lang string

// Languages of posts. Russian is the original, every other language is a cached translation.
const (
	LangRU Lang = "ru"
	LangEN Lang = "en"
)

// TranslatedLangs returns every language except the original.
func TranslatedLangs() []Lang {
	return []Lang{LangEN}
}

// ParseLang returns the language from a query. An unknown value means the original.
func ParseLang(text string) Lang {
	if slices.Contains(TranslatedLangs(), Lang(text)) {
		return Lang(text)
	}

	return LangRU
}
