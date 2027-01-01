// Package oauth signs people in through Google and Yandex.
package oauth

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/oauth"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	consentsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/consents"
	usersrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/users"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/session"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

const (
	challengeTTL = 10 * time.Minute
	// claimTTL is how long a failed request keeps the person from trying again.
	claimTTL = 30 * time.Second
)

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service signs people in through a provider.
type Service interface {
	// AuthorizeURL returns the page of the provider. The provider sends the state back.
	AuthorizeURL(provider entities.OAuthProvider, state string) (string, error)
	// SignIn uses the code from the callback. The result is a session or, when the person must first agree
	// to the text about personal data, a consent token.
	SignIn(ctx context.Context, provider entities.OAuthProvider, code string) (Result, error)
	// AcceptConsent finishes a sign-in that waited for the consent. It creates the account when there is none.
	AcceptConsent(ctx context.Context, consentToken string) (entities.User, entities.Session, error)
}

// Transactor runs several writes as one.
type Transactor interface {
	DoInTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

// Result has either a session or a consent token.
type Result struct {
	Session      entities.Session
	ConsentToken string
}

// Dependencies has everything that the service needs.
type Dependencies struct {
	Clients    map[entities.OAuthProvider]oauth.Client
	Users      usersrepo.Repository
	Consents   consentsrepo.Repository
	Sessions   session.Service
	Transactor Transactor
	// Secret encrypts consent tokens.
	Secret string
}

type service struct {
	Dependencies

	sealer *profileSealer
}

// New creates the service.
func New(dependencies Dependencies) (Service, error) {
	sealer, err := newProfileSealer(dependencies.Secret)
	if err != nil {
		return nil, err
	}

	return &service{Dependencies: dependencies, sealer: sealer}, nil
}

func (s *service) AuthorizeURL(provider entities.OAuthProvider, state string) (string, error) {
	client := s.Clients[provider]
	if !client.IsConfigured() {
		names := map[entities.OAuthProvider]string{entities.OAuthGoogle: "Google", entities.OAuthYandex: "Yandex"}

		return "", apperr.New(http.StatusInternalServerError, names[provider]+" OAuth is not configured")
	}

	return client.AuthorizeURL(state), nil
}

func (s *service) SignIn(ctx context.Context, provider entities.OAuthProvider, code string) (Result, error) {
	profile, err := s.Clients[provider].GetProfile(ctx, code)
	if err != nil {
		return Result{}, err
	}

	user, err := s.Users.GetUserByEmail(ctx, profile.Email)
	if err != nil && !errors.Is(err, repositories.ErrNotFound) {
		return Result{}, err
	}

	// An account with an unconfirmed address may belong to somebody who only typed it, so it goes the long way too.
	if !user.IsEmailVerified || !user.HasCurrentConsent() {
		token, err := s.createChallenge(ctx, profile)

		return Result{ConsentToken: token}, err
	}

	if user.IsLocked {
		return Result{}, session.ErrAccountLocked
	}

	if err = s.Users.LinkOAuthAccount(ctx, user.ID, profile); err != nil {
		return Result{}, err
	}

	opened, err := s.Sessions.Open(ctx, user)

	return Result{Session: opened}, err
}

func (s *service) AcceptConsent(ctx context.Context, consentToken string) (entities.User, entities.Session, error) {
	var (
		user   entities.User
		opened entities.Session
	)

	hash, claimID := utils.HashToken(consentToken), utils.RandomToken()

	if err := s.claim(ctx, hash, claimID); err != nil {
		return user, opened, err
	}

	profile, err := s.sealer.open(consentToken)
	if err != nil {
		return user, opened, errConsentOver()
	}

	err = s.Transactor.DoInTransaction(ctx, func(ctx context.Context) error {
		if user, err = s.saveUser(ctx, profile); err != nil {
			return err
		}

		if opened, err = s.Sessions.Open(ctx, user); err != nil {
			return err
		}

		err = s.Consents.DeleteChallenge(ctx, hash, claimID)
		if errors.Is(err, repositories.ErrNotFound) {
			return apperr.Conflict("Не удалось завершить OAuth-согласие, повторите попытку")
		}

		return err
	})

	return user, opened, err
}

func (s *service) createChallenge(ctx context.Context, profile entities.OAuthProfile) (string, error) {
	if err := s.Consents.DeleteExpiredChallenges(ctx); err != nil {
		return "", err
	}

	token, err := s.sealer.seal(profile)
	if err != nil {
		return "", err
	}

	return token, s.Consents.CreateChallenge(ctx, utils.HashToken(token), time.Now().Add(challengeTTL))
}

// claim protects from two requests that finish one sign-in together.
func (s *service) claim(ctx context.Context, tokenHash, claimID string) error {
	err := s.Consents.ClaimChallenge(ctx, tokenHash, claimID, time.Now().Add(claimTTL))
	if !errors.Is(err, repositories.ErrNotFound) {
		return err
	}

	exists, err := s.Consents.HasChallenge(ctx, tokenHash)
	if err != nil {
		return err
	}

	if exists {
		return apperr.Conflict("Согласие уже обрабатывается, повторите через несколько секунд")
	}

	return errConsentOver()
}

// saveUser finds the account of the profile or creates it, then connects it with the provider.
func (s *service) saveUser(ctx context.Context, profile entities.OAuthProfile) (entities.User, error) {
	byProvider, err := optional(s.Users.GetUserByProviderID(ctx, profile.Provider, profile.ProviderUserID))
	if err != nil {
		return entities.User{}, err
	}

	byEmail, err := optional(s.Users.GetUserByEmail(ctx, profile.Email))
	if err != nil {
		return entities.User{}, err
	}

	if byProvider != nil && byEmail != nil && byProvider.ID != byEmail.ID {
		return entities.User{}, apperr.Conflict("Этот OAuth-аккаунт уже связан с другим пользователем")
	}

	user := cmp.Or(byProvider, byEmail)
	if user == nil {
		user = &entities.User{ID: uuid.NewString(), Name: profile.Name, Email: profile.Email, Role: entities.RoleUser}

		if err = s.Users.CreateUser(ctx, *user); err != nil {
			return entities.User{}, err
		}
	}

	if user.IsLocked {
		return entities.User{}, apperr.Forbidden("Аккаунт заблокирован")
	}

	// Anybody could register this address with a password of their own. Only the provider proved who owns it.
	if byProvider == nil && !user.IsEmailVerified {
		if err = s.Users.ClearCredentials(ctx, user.ID); err != nil {
			return entities.User{}, err
		}
	}

	if err = s.Users.LinkOAuthAccount(ctx, user.ID, profile); err != nil {
		return entities.User{}, err
	}

	return *user, s.Users.SaveConsent(ctx, user.ID, entities.PersonalDataConsentVersion)
}

func errConsentOver() error {
	return apperr.New(http.StatusGone, "Ссылка согласия недействительна или устарела")
}

// optional turns a missing account into nil.
func optional(user entities.User, err error) (*entities.User, error) {
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &user, nil
}
