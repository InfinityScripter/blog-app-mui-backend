// Package dogsadmin opens and checks sessions of the trainer on teacher.dog. The admins of the blog have no access there.
package dogsadmin

import (
	"crypto/subtle"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
)

const (
	sessionTTL = 7 * 24 * time.Hour
	// scope separates these sessions from any other token.
	scope = "dogs-admin"
)

// Service works with admin sessions.
type Service interface {
	// Login exchanges the password for a session token.
	Login(password string) (string, error)
	VerifySession(token string) bool
}

type claims struct {
	jwt.RegisteredClaims

	Scope string `json:"scope"`
}

type service struct {
	password string
	secret   []byte
}

// New creates the service. Without a password or a secret nobody can sign in.
func New(password, secret string) Service {
	return &service{password: password, secret: []byte(secret)}
}

func (s *service) Login(password string) (string, error) {
	if s.password == "" {
		return "", apperr.Unavailable("Dogs admin password is not configured")
	}

	if subtle.ConstantTimeCompare([]byte(password), []byte(s.password)) != 1 {
		return "", apperr.Unauthorized(apperr.MessageUnauthorized)
	}

	if len(s.secret) == 0 {
		return "", apperr.Unavailable("Dogs admin session secret is not configured")
	}

	now := time.Now()

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		Scope: scope,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(sessionTTL)),
		},
	}).SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("dogs admin: sign session: %w", err)
	}

	return token, nil
}

func (s *service) VerifySession(token string) bool {
	// Anybody can sign a token with an empty key.
	if len(s.secret) == 0 {
		return false
	}

	parsed := new(claims)

	_, err := jwt.ParseWithClaims(token, parsed, func(*jwt.Token) (any, error) {
		return s.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	return err == nil && parsed.Scope == scope
}
