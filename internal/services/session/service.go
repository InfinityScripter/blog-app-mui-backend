// Package session opens, continues and closes sessions of blog users.
package session

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	sessionsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/sessions"
	usersrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/users"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/token"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// Reasons why an existing account gets no session.
var (
	ErrAccountLocked = apperr.Forbidden(
		"Account locked due to too many failed sign-in attempts. Reset your password to unlock.",
	)
	ErrConsentRequired = apperr.New(
		http.StatusPreconditionRequired,
		"Подтвердите согласие на обработку персональных данных, чтобы продолжить вход.",
	).With("requiresPersonalDataConsent", true)
)

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service works with sessions.
type Service interface {
	Open(ctx context.Context, user entities.User) (entities.Session, error)
	// Refresh exchanges a refresh token for a new session. A token works once: the second use closes the whole session,
	// because one of the two owners is a thief.
	Refresh(ctx context.Context, refreshToken string) (entities.Session, entities.User, error)
	// Close does nothing when the token is unknown.
	Close(ctx context.Context, refreshToken string) error
	CloseAll(ctx context.Context, userID string) error
}

type service struct {
	sessions sessionsrepo.Repository
	users    usersrepo.Repository
	tokens   token.Service
	// ttl is how long a refresh token works.
	ttl time.Duration
}

// New creates the service.
func New(sessions sessionsrepo.Repository, users usersrepo.Repository, tokens token.Service, ttl time.Duration) Service {
	return &service{sessions: sessions, users: users, tokens: tokens, ttl: ttl}
}

func (s *service) Open(ctx context.Context, user entities.User) (entities.Session, error) {
	return s.issue(ctx, user, uuid.NewString())
}

func (s *service) Refresh(ctx context.Context, refreshToken string) (entities.Session, entities.User, error) {
	hash := utils.HashToken(refreshToken)

	current, err := s.sessions.ConsumeToken(ctx, hash)
	if errors.Is(err, repositories.ErrNotFound) {
		return s.refuse(ctx, hash, apperr.Unauthorized(apperr.MessageUnauthorized))
	}

	if err != nil {
		return entities.Session{}, entities.User{}, err
	}

	if !time.Now().Before(current.ExpiresAt) {
		return entities.Session{}, entities.User{}, apperr.Unauthorized(apperr.MessageUnauthorized)
	}

	user, err := s.users.GetUserByID(ctx, current.UserID)

	switch {
	case errors.Is(err, repositories.ErrNotFound):
		return s.refuse(ctx, hash, apperr.Unauthorized(apperr.MessageUnauthorized))
	case err != nil:
		return entities.Session{}, entities.User{}, err
	case user.IsLocked:
		return s.refuse(ctx, hash, ErrAccountLocked)
	case !user.HasCurrentConsent():
		return s.refuse(ctx, hash, ErrConsentRequired)
	}

	session, err := s.issue(ctx, user, current.FamilyID)

	return session, user, err
}

func (s *service) Close(ctx context.Context, refreshToken string) error {
	return s.sessions.RevokeFamily(ctx, utils.HashToken(refreshToken))
}

func (s *service) CloseAll(ctx context.Context, userID string) error {
	return s.sessions.RevokeUserTokens(ctx, userID)
}

// refuse closes the session and returns the reason.
func (s *service) refuse(ctx context.Context, tokenHash string, reason error) (entities.Session, entities.User, error) {
	if err := s.sessions.RevokeFamily(ctx, tokenHash); err != nil {
		reason = err
	}

	return entities.Session{}, entities.User{}, reason
}

func (s *service) issue(ctx context.Context, user entities.User, familyID string) (entities.Session, error) {
	accessToken, err := s.tokens.SignAccess(user.ID, user.Role)
	if err != nil {
		return entities.Session{}, err
	}

	session := entities.Session{AccessToken: accessToken, RefreshToken: utils.RandomToken(), CSRFToken: utils.RandomToken()}

	var userAgent *string
	if agent := requestctx.GetMeta(ctx).UserAgent; agent != "" {
		userAgent = &agent
	}

	err = s.sessions.CreateToken(ctx, entities.RefreshToken{
		ID:        uuid.NewString(),
		UserID:    user.ID,
		TokenHash: utils.HashToken(session.RefreshToken),
		FamilyID:  familyID,
		ExpiresAt: time.Now().Add(s.ttl),
		UserAgent: userAgent,
	})
	if err != nil {
		return entities.Session{}, err
	}

	return session, nil
}
