package utils

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"OpenAI-GPT-4o mini-2024": "openai-gpt-4o-mini-2024",
		"  Claude 3.5 (new)!  ":   "claude-3-5-new",
		"Алиса 5":                 "5",
		"Алиса":                   "",
	}

	for text, want := range cases {
		require.Equal(t, want, Slugify(text), text)
	}
}
