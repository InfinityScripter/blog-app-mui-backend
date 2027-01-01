package token

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

func TestServiceRoundTrip(t *testing.T) {
	service := New("secret", time.Minute)

	signed, err := service.SignAccess("user-1", entities.RoleAdmin)
	require.NoError(t, err)

	actor, err := service.VerifyAccess(signed)
	require.NoError(t, err)
	require.Equal(t, &entities.Actor{ID: "user-1", Role: entities.RoleAdmin}, actor)
}

func TestServiceRejects(t *testing.T) {
	service := New("secret", time.Minute)

	foreign, err := New("other", time.Minute).SignAccess("user-1", entities.RoleAdmin)
	require.NoError(t, err)

	expired, err := New("secret", -time.Minute).SignAccess("user-1", entities.RoleAdmin)
	require.NoError(t, err)

	unsigned, err := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{"userId": "user-1", "role": "admin"}).
		SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)

	for name, token := range map[string]string{
		"foreign key": foreign, "expired": expired, "unsigned": unsigned, "garbage": "abc", "empty": "",
	} {
		_, err = service.VerifyAccess(token)
		require.ErrorIs(t, err, ErrInvalid, name)
	}
}

func TestServiceTokenWithoutRoleIsUser(t *testing.T) {
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"userId": "user-1"}).SignedString([]byte("secret"))
	require.NoError(t, err)

	actor, err := New("secret", time.Minute).VerifyAccess(signed)
	require.NoError(t, err)
	require.Equal(t, entities.RoleUser, actor.Role)
}
