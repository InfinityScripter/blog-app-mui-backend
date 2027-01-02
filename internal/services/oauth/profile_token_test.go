package oauth

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

func TestProfileSealer(t *testing.T) {
	sealer, err := newProfileSealer("secret")
	require.NoError(t, err)

	another, err := newProfileSealer("another secret")
	require.NoError(t, err)

	profile := entities.OAuthProfile{
		Provider: entities.OAuthGoogle, ProviderUserID: "1", Email: "a@b.com", Name: "Анна", AvatarURL: new("/a.png"),
	}

	token, err := sealer.seal(profile)
	require.NoError(t, err)
	require.NotContains(t, token, "a@b.com")

	opened, err := sealer.open(token)
	require.NoError(t, err)
	require.Equal(t, profile, opened)

	_, err = another.open(token)
	require.ErrorIs(t, err, errBrokenToken)

	for _, broken := range []string{"", "no dot", "a.", "a.!!!", "a.c2hvcnQ", token[:len(token)-4] + "AAAA"} {
		_, err = sealer.open(broken)
		require.ErrorIs(t, err, errBrokenToken, broken)
	}
}
