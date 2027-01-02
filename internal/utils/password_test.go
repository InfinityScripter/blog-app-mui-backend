package utils

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPassword(t *testing.T) {
	// 100 bytes, and bcrypt reads only 72 of them.
	long := strings.Repeat("я", 50)
	// Made by the library that created most of the stored hashes.
	oldHash := "$2b$10$XBOmNTXyKByU8JYO1jsRGuGq.UPvoOtz8GiLkR6sfMmtXkJARyjAS"

	require.True(t, MatchesPassword(oldHash, long))

	for _, password := range []string{"password123", long} {
		hash, err := HashPassword(password)
		require.NoError(t, err)
		require.True(t, MatchesPassword(hash, password))
		require.False(t, MatchesPassword(hash, "another"))
	}

	require.False(t, MatchesPassword("not a hash", "password123"))
}
