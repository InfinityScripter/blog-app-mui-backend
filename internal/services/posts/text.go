package posts

import (
	"regexp"
	"strings"
)

const wordsPerMinute = 200

var (
	htmlTag    = regexp.MustCompile(`<[^>]*>`)
	htmlEntity = regexp.MustCompile(`(?i)&[a-z]+;`)
	// whitespace is \s of JavaScript: the same class in Go has only ASCII spaces.
	whitespace     = regexp.MustCompile(`[\s\v\p{Z}\x{FEFF}]+`)
	notSlugSymbols = regexp.MustCompile(`[^a-z0-9-]`)
)

// ReadingTime returns whole minutes to read HTML, at least one.
// The site has the same rule for the page of a post, both numbers must match.
func ReadingTime(content string) int {
	text := htmlEntity.ReplaceAllString(htmlTag.ReplaceAllString(content, " "), " ")
	words := len(strings.Fields(text))

	return max(1, (words+wordsPerMinute/2)/wordsPerMinute)
}

// slug drops everything except Latin letters and digits, the site builds the slug of a title in the same way.
func slug(title string) string {
	return notSlugSymbols.ReplaceAllString(whitespace.ReplaceAllString(strings.ToLower(title), "-"), "")
}
