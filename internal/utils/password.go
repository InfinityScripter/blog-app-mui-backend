package utils

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

const (
	passwordCost = 10
	// maxPasswordBytes is how much of a password bcrypt reads. The library refuses longer ones, so the rest is cut off.
	maxPasswordBytes = 72
)

// HashPassword returns the bcrypt hash of a password.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password[:min(len(password), maxPasswordBytes)]), passwordCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}

	return string(hash), nil
}

// MatchesPassword compares a password with a bcrypt hash.
func MatchesPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
