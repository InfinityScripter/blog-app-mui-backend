package posts

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReadingTime(t *testing.T) {
	words := func(count int) string { return strings.Repeat("слово ", count) }

	for name, test := range map[string]struct {
		content string
		minutes int
	}{
		"empty":                          {content: "", minutes: 1},
		"only tags":                      {content: "<p><br/></p>", minutes: 1},
		"short":                          {content: "<p>" + words(200) + "</p>", minutes: 1},
		"half a minute is rounded up":    {content: words(300), minutes: 2},
		"less than half is rounded down": {content: words(299), minutes: 1},
		"tags split words":               {content: strings.Repeat("<li>a</li>", 600), minutes: 3},
		"entities are not words":         {content: strings.Repeat("a&nbsp;&AMP; ", 600), minutes: 3},
		"a tag may have several lines":   {content: words(600) + "<img\nalt='" + words(600) + "'>", minutes: 3},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, test.minutes, ReadingTime(test.content))
		})
	}
}

func TestSlug(t *testing.T) {
	require.Equal(t, "gpt-5--released", slug("GPT-5  – Released!"))
	require.Equal(t, "-gpt", slug("Новый GPT"))
	require.Equal(t, "gpt-5-", slug("GPT\u00a05\u202f\ufeffвышла"))
}
