package dogsadmin_test

import (
	"net/http"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsadmin"
)

func TestSession(t *testing.T) {
	service := dogsadmin.New("password", "secret")

	token, err := service.Login("password")

	require.NoError(t, err)
	assert.True(t, service.VerifySession(token))
	assert.False(t, dogsadmin.New("password", "other secret").VerifySession(token))
}

func TestLoginRefuses(t *testing.T) {
	tests := map[string]struct {
		password, secret, input string
		status                  int
	}{
		"wrong password":       {"password", "secret", "passwore", http.StatusUnauthorized},
		"no password is set":   {"", "secret", "", http.StatusServiceUnavailable},
		"no secret is set":     {"password", "", "password", http.StatusServiceUnavailable},
		"guess without secret": {"password", "", "guess", http.StatusUnauthorized},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := dogsadmin.New(test.password, test.secret).Login(test.input)

			var failure *apperr.Error

			require.ErrorAs(t, err, &failure)
			assert.Equal(t, test.status, failure.Status)
		})
	}
}

func TestEmptySecretOpensNothing(t *testing.T) {
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"scope": "dogs-admin"}).SignedString([]byte{})
	require.NoError(t, err)

	assert.False(t, dogsadmin.New("password", "").VerifySession(token))
}
