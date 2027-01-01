// Package auth registers people and signs them in with a password.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	usersrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/users"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/mailer"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/session"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

const (
	// maxFailedLogins is how many wrong passwords in a row lock the account.
	maxFailedLogins     = 5
	verificationCodeTTL = 24 * time.Hour
	resetCodeTTL        = time.Hour

	minCode = 100_000
	maxCode = 999_999
)

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service works with passwords and codes from letters. Addresses must be normalized: no spaces, small letters.
type Service interface {
	// SignUp creates an account and sends a code. created is false when the address is taken.
	SignUp(ctx context.Context, form SignUpForm) (user entities.User, created bool, err error)
	Verify(ctx context.Context, email, code string) (entities.User, error)
	// ResendVerification does nothing when there is nothing to confirm.
	ResendVerification(ctx context.Context, email string) error
	// SendResetCode does nothing when there is no account.
	SendResetCode(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, email, code, password string) (entities.User, error)
	SignIn(ctx context.Context, form SignInForm) (entities.User, entities.Session, error)
}

// Background runs work that the answer does not wait for.
type Background interface {
	Do(ctx context.Context, name string, task func(ctx context.Context) error)
}

// SignUpForm is a new account.
type SignUpForm struct {
	Email    string
	Password string
	Name     string
}

// SignInForm is an attempt to sign in.
type SignInForm struct {
	Email    string
	Password string
	// Consent is true when the person has just agreed to the current text about personal data.
	Consent bool
}

type service struct {
	users       usersrepo.Repository
	sessions    session.Service
	mailer      mailer.Service
	background  Background
	frontendURL string
}

// New creates the service. frontendURL is the address of the site for links in letters.
func New(
	users usersrepo.Repository,
	sessions session.Service,
	mailer mailer.Service,
	background Background,
	frontendURL string,
) Service {
	return &service{users: users, sessions: sessions, mailer: mailer, background: background, frontendURL: frontendURL}
}

func (s *service) SignUp(ctx context.Context, form SignUpForm) (user entities.User, created bool, err error) {
	if !s.mailer.IsConfigured() {
		return user, false, apperr.Unavailable("Email service is not configured. Registration is temporarily unavailable.")
	}

	_, err = s.users.GetUserByEmail(ctx, form.Email)
	if !errors.Is(err, repositories.ErrNotFound) {
		return user, false, err
	}

	user, code, err := newUser(form)
	if err != nil {
		return user, false, err
	}

	// Two equal requests may pass the check above together.
	if err = s.users.CreateUser(ctx, user); errors.Is(err, repositories.ErrDuplicate) {
		return user, false, nil
	}

	if err != nil {
		return user, false, err
	}

	return user, true, s.sendVerification(ctx, form.Email, code)
}

func (s *service) Verify(ctx context.Context, email, code string) (entities.User, error) {
	user, err := s.users.GetUserByEmail(ctx, email)

	switch {
	case errors.Is(err, repositories.ErrNotFound):
		return user, apperr.BadRequest("User not found with this email")
	case err != nil:
		return user, err
	case user.IsEmailVerified:
		return user, apperr.BadRequest("Email is already verified")
	case !matchesCode(user.EmailVerificationCode, code):
		return user, apperr.BadRequest("Invalid verification code")
	case user.EmailVerificationExpires != nil && time.Now().After(*user.EmailVerificationExpires):
		return user, apperr.BadRequest("Verification code has expired")
	}

	return user, s.users.ConfirmEmail(ctx, user.ID)
}

func (s *service) ResendVerification(ctx context.Context, email string) error {
	user, err := s.users.GetUserByEmail(ctx, email)
	if errors.Is(err, repositories.ErrNotFound) || err == nil && user.IsEmailVerified {
		return nil
	}

	if err != nil {
		return err
	}

	code, err := newCode()
	if err != nil {
		return err
	}

	if err = s.users.SetVerificationCode(ctx, user.ID, code, time.Now().Add(verificationCodeTTL)); err != nil {
		return err
	}

	// A slow answer would tell that the account exists.
	s.background.Do(ctx, "send verification code", func(ctx context.Context) error {
		return s.sendVerification(ctx, email, code)
	})

	return nil
}

func (s *service) SendResetCode(ctx context.Context, email string) error {
	user, err := s.users.GetUserByEmail(ctx, email)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil
	}

	if err != nil {
		return err
	}

	code, err := newCode()
	if err != nil {
		return err
	}

	if err = s.users.SetResetCode(ctx, user.ID, code, time.Now().Add(resetCodeTTL)); err != nil {
		return err
	}

	// A slow answer would tell that the account exists.
	s.background.Do(ctx, "send reset code", func(ctx context.Context) error {
		letter, err := s.resetPasswordLetter(user.Email, code)
		if err != nil {
			return err
		}

		return s.mailer.Send(ctx, letter)
	})

	return nil
}

func (s *service) ResetPassword(ctx context.Context, email, code, password string) (entities.User, error) {
	user, err := s.users.GetUserByEmail(ctx, email)
	if err != nil && !errors.Is(err, repositories.ErrNotFound) {
		return user, err
	}

	// One text for every reason: the answer must not tell whether the account exists.
	isAlive := user.PasswordResetExpires != nil && time.Now().Before(*user.PasswordResetExpires)
	if !isAlive || !matchesCode(user.PasswordResetCode, code) {
		return user, apperr.BadRequest("Invalid or expired reset code")
	}

	hash, err := utils.HashPassword(password)
	if err != nil {
		return user, err
	}

	return user, s.users.ResetPassword(ctx, user.ID, hash)
}

func (s *service) SignIn(ctx context.Context, form SignInForm) (entities.User, entities.Session, error) {
	user, err := s.checkPassword(ctx, form.Email, form.Password)
	if err != nil {
		return user, entities.Session{}, err
	}

	if !user.IsEmailVerified {
		return user, entities.Session{}, apperr.Forbidden("Please verify your email before signing in").
			With("requiresVerification", true)
	}

	if !user.HasCurrentConsent() {
		if !form.Consent {
			return user, entities.Session{}, session.ErrConsentRequired
		}

		if err = s.users.SaveConsent(ctx, user.ID, entities.PersonalDataConsentVersion); err != nil {
			return user, entities.Session{}, err
		}
	}

	if user.FailedLoginAttempts > 0 {
		if err = s.users.ClearFailedLogins(ctx, user.ID); err != nil {
			return user, entities.Session{}, err
		}
	}

	opened, err := s.sessions.Open(ctx, user)

	return user, opened, err
}

func (s *service) checkPassword(ctx context.Context, email, password string) (entities.User, error) {
	wrongCredentials := apperr.BadRequest("Wrong email or password")
	user, err := s.users.GetUserByEmail(ctx, email)

	switch {
	case errors.Is(err, repositories.ErrNotFound):
		return user, wrongCredentials
	case err != nil:
		return user, err
	case user.IsLocked:
		return user, session.ErrAccountLocked
	case user.PasswordHash == nil:
		return user, wrongCredentials
	case utils.MatchesPassword(*user.PasswordHash, password):
		return user, nil
	}

	if err = s.users.AddFailedLogin(ctx, user.ID, maxFailedLogins); err != nil {
		return user, err
	}

	return user, wrongCredentials
}

func (s *service) sendVerification(ctx context.Context, email, code string) error {
	letter, err := s.verificationLetter(email, code)
	if err != nil {
		return err
	}

	return s.mailer.Send(ctx, letter)
}

func newUser(form SignUpForm) (user entities.User, code string, err error) {
	hash, err := utils.HashPassword(form.Password)
	if err != nil {
		return user, "", err
	}

	code, err = newCode()
	if err != nil {
		return user, "", err
	}

	now := time.Now()

	return entities.User{
		ID:                         uuid.NewString(),
		Name:                       form.Name,
		Email:                      form.Email,
		PasswordHash:               &hash,
		Role:                       entities.RoleUser,
		EmailVerificationCode:      &code,
		EmailVerificationExpires:   new(now.Add(verificationCodeTTL)),
		PersonalDataConsentAt:      &now,
		PersonalDataConsentVersion: new(entities.PersonalDataConsentVersion),
	}, code, nil
}

// newCode returns six random digits.
func newCode() (string, error) {
	number, err := rand.Int(rand.Reader, big.NewInt(maxCode-minCode+1))
	if err != nil {
		return "", fmt.Errorf("make a code: %w", err)
	}

	return fmt.Sprint(minCode + number.Int64()), nil
}

func matchesCode(stored *string, code string) bool {
	return stored != nil && subtle.ConstantTimeCompare([]byte(*stored), []byte(code)) == 1
}
