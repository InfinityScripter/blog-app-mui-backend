package entities_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

func TestModelKey(t *testing.T) {
	require.Equal(t, "google:gemini4neon", entities.ModelKey("Google DeepMind", "Gemini 4_Neon"))
	require.Equal(t, entities.ModelKey("SpaceXAI", "Grok 5"), entities.ModelKey("xAI", "grok-5"))
	require.Equal(t, entities.ModelKey("SpaceX", "Grok 5"), entities.ModelKey("xAI", "grok-5"))
	require.NotEqual(t, entities.ModelKey("OpenAI", "GPT-6.1"), entities.ModelKey("OpenAI", "GPT-61"))
}

func TestReadingJSON(t *testing.T) {
	const text = `[64.5,100,2000,1.25,null,null]`

	var reading entities.Reading

	require.NoError(t, json.Unmarshal([]byte(text), &reading))
	require.Equal(t, entities.Reading{Score: 64.5, Tokens: 100, TotalTokens: 2000, Cost: new(1.25)}, reading)

	data, err := json.Marshal(reading)
	require.NoError(t, err)
	require.JSONEq(t, text, string(data))

	for _, wrong := range []string{`[1,2,3]`, `[null,2,3,null,null,null]`, `["1",2,3,4,5,6]`, `{}`} {
		require.Error(t, json.Unmarshal([]byte(wrong), &reading), wrong)
	}
}
