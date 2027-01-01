package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

const tokenBytes = 32

// RandomToken returns 256 random bits that are safe in an address and in a cookie.
func RandomToken() string {
	data := make([]byte, tokenBytes)
	// The reader never fails: without random numbers the program stops.
	_, _ = rand.Read(data)

	return base64.RawURLEncoding.EncodeToString(data)
}

// HashToken returns the form in which the database keeps a token. A leaked table does not open a session.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}
