// Package token signs and checks the short-lived access tokens of blog users.
package token

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

// ErrInvalid means that the token is broken, expired or signed with another key.
var ErrInvalid = errors.New("invalid token")

// Service works with access tokens.
type Service interface {
	SignAccess(userID string, role entities.Role) (string, error)
	VerifyAccess(token string) (*entities.Actor, error)
}

type claims struct {
	jwt.RegisteredClaims

	UserID string        `json:"userId"`
	Role   entities.Role `json:"role,omitempty"`
}

type service struct {
	secret []byte
	ttl    time.Duration
}

// New creates the service. ttl is the life of an access token.
func New(secret string, ttl time.Duration) Service {
	return &service{secret: []byte(secret), ttl: ttl}
}

func (s *service) SignAccess(userID string, role entities.Role) (string, error) {
	now := time.Now()

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
		},
	}).SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("token: sign: %w", err)
	}

	return signed, nil
}

func (s *service) VerifyAccess(token string) (*entities.Actor, error) {
	parsed := new(claims)

	_, err := jwt.ParseWithClaims(token, parsed, func(*jwt.Token) (any, error) {
		return s.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || parsed.UserID == "" {
		return nil, ErrInvalid
	}

	role := parsed.Role
	if role == "" {
		role = entities.RoleUser
	}

	return &entities.Actor{ID: parsed.UserID, Role: role}, nil
}
