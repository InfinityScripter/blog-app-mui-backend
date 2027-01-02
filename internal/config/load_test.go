package config

import (
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	static "github.com/InfinityScripter/blog-app-mui-backend/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

func variables(values map[string]string) Lookup {
	return func(name string) (string, bool) {
		value, ok := values[name]

		return value, ok
	}
}

func TestLoadDefaults(t *testing.T) {
	config, err := Load(static.Files, EnvironmentLocal, variables(nil))

	require.NoError(t, err)
	require.Equal(t, "127.0.0.1:7272", config.HTTPServer.ListenAddress)
	require.Equal(t, 15*time.Minute, config.Auth.AccessTTL.Std())
	require.Equal(t, 30*day, config.Auth.RefreshTTL.Std())
	require.False(t, config.HTTPServer.SecureCookies)
	require.False(t, config.Flags[entities.FlagPdCollection])
	require.Len(t, config.Flags, len(entities.AllFlags()))
}

func TestLoadReadsEnvironment(t *testing.T) {
	config, err := Load(static.Files, EnvironmentProduction, variables(map[string]string{
		"JWT_SECRET":            `s3cr#t: "quoted" ${x}`,
		"JWT_EXPIRES_IN":        "3 days",
		"PD_COLLECTION_ENABLED": "true",
		"COOKIE_DOMAIN":         ".aifirst.us.com",
		"TRUSTED_PROXY_HOPS":    "2",
	}))

	require.NoError(t, err)
	require.Equal(t, 3*day, config.Auth.RefreshTTL.Std())
	require.Equal(t, ".aifirst.us.com", config.HTTPServer.CookieDomain)
	require.Equal(t, 2, config.HTTPServer.TrustedProxyHops)
	require.True(t, config.HTTPServer.SecureCookies)
	require.True(t, config.Flags[entities.FlagPdCollection])
	require.Equal(t, EnvironmentProduction, config.Environment)
}

func TestLoadKeepsSecretText(t *testing.T) {
	secret := `a#b: 'c' "d" \e {f} ${JWT_SECRET}`

	config, err := Load(static.Files, EnvironmentLocal, variables(map[string]string{"JWT_SECRET": secret}))

	require.NoError(t, err)
	require.Equal(t, secret, config.Auth.JWTSecret)
}

func TestLoadRefusesProductionWithoutSecret(t *testing.T) {
	_, err := Load(static.Files, EnvironmentProduction, variables(nil))

	require.ErrorContains(t, err, "JWT_SECRET")
}

func TestLoadRefusesWrongListenAddress(t *testing.T) {
	for _, address := range []string{"7272", "127.0.0.1", "127.0.0.1:99999"} {
		_, err := Load(static.Files, EnvironmentLocal, variables(map[string]string{"HTTP_LISTEN_ADDRESS": address}))

		require.ErrorContains(t, err, "HTTP_LISTEN_ADDRESS", address)
	}
}

// The example is the only list of variables for the person who sets up the server.
func TestEnvExampleListsVariablesWithDefaults(t *testing.T) {
	// arrange
	text, err := os.ReadFile("../../.env.example")
	require.NoError(t, err)

	example := make(map[string]string)

	for line := range strings.Lines(string(text)) {
		if name, value, ok := strings.Cut(strings.TrimSpace(line), "="); ok && !strings.HasPrefix(name, "#") {
			example[name] = value
		}
	}

	// cmd/app reads APP_ENV itself.
	known := map[string]bool{"APP_ENV": true}
	defaults, err := Load(static.Files, EnvironmentLocal, func(name string) (string, bool) {
		known[name] = true

		return "", false
	})
	require.NoError(t, err)

	// act
	config, err := Load(static.Files, EnvironmentLocal, variables(example))

	// assert
	require.NoError(t, err)
	require.Equal(t, defaults, config)
	require.Equal(t, slices.Sorted(maps.Keys(known)), slices.Sorted(maps.Keys(example)))
}

func TestParseDuration(t *testing.T) {
	cases := map[string]time.Duration{
		"15m":    15 * time.Minute,
		"30d":    30 * day,
		"3 days": 3 * day,
		"900":    15 * time.Minute,
		"250ms":  250 * time.Millisecond,
	}

	for text, want := range cases {
		got, err := ParseDuration(text)

		require.NoError(t, err, text)
		require.Equal(t, want, got, text)
	}

	_, err := ParseDuration("soon")
	require.Error(t, err)
}
