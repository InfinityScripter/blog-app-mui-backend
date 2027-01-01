// Package newsletter keeps subscriptions and sends letters to subscribers.
package newsletter

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	newsletterrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/newsletter"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/mailer"
)

const (
	// confirmTTL is also in the text of the letter.
	confirmTTL = 24 * time.Hour
	// maxParallelLetters is low because a mail provider refuses many connections from one account.
	maxParallelLetters = 5
	// digestTimeout limits one digest when the mail server is slow. The write-timeout in the spec must be longer.
	digestTimeout = 15 * time.Minute
)

const messageWrongLink = "Ссылка недействительна"

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service works with the newsletter.
type Service interface {
	// Subscribe saves the address and sends a confirmation letter. It succeeds only when the mail server
	// accepts the letter. After a failure the person can try again and gets a new link.
	Subscribe(ctx context.Context, email, consentVersion string) (entities.Subscriber, error)
	Confirm(ctx context.Context, token string) (entities.Subscriber, error)
	// Unsubscribe returns the address. It may be called many times.
	Unsubscribe(ctx context.Context, token string) (string, error)
	// SendDigest sends the letter to every confirmed subscriber. A failed letter does not stop the others.
	// Letters that do not start before the time limit count as failed.
	SendDigest(ctx context.Context, digest Digest) (Delivery, error)
}

// Digest is a letter for all subscribers.
type Digest struct {
	Subject string
	HTML    string
}

// Delivery counts the letters of one digest.
type Delivery struct {
	Sent   int
	Failed int
}

type service struct {
	repository newsletterrepo.Repository
	mailer     mailer.Service
	siteURL    string
	logger     *zap.Logger
}

// New creates the service. siteURL is the address of the site for links in letters.
func New(repository newsletterrepo.Repository, mailer mailer.Service, siteURL string, logger *zap.Logger) Service {
	return &service{repository: repository, mailer: mailer, siteURL: siteURL, logger: logger}
}

func (s *service) Subscribe(ctx context.Context, email, consentVersion string) (entities.Subscriber, error) {
	if err := s.repository.DeleteExpiredRequests(ctx); err != nil {
		return entities.Subscriber{}, err
	}

	request := entities.SubscriptionRequest{
		ID:               uuid.NewString(),
		Email:            email,
		ConfirmToken:     uuid.NewString(),
		ConfirmExpiresAt: time.Now().Add(confirmTTL),
		UnsubscribeToken: uuid.NewString(),
		ConsentVersion:   consentVersion,
	}

	subscriber, err := s.repository.SaveRequest(ctx, request)
	if err != nil {
		return subscriber, err
	}

	if subscriber.Status == entities.SubscriberConfirmed {
		return subscriber, apperr.Conflict("Вы уже подписаны")
	}

	if err = s.mailer.Send(ctx, s.newConfirmLetter(email, request.ConfirmToken)); err != nil {
		return subscriber, errors.New("newsletter: send confirmation: " + withoutAddress(err, email))
	}

	return subscriber, nil
}

func (s *service) Confirm(ctx context.Context, token string) (entities.Subscriber, error) {
	expiresAt, err := s.repository.GetConfirmExpiration(ctx, token)
	if err != nil {
		return entities.Subscriber{}, explainToken(err)
	}

	if expiresAt != nil && expiresAt.Before(time.Now()) {
		if err = s.repository.DeleteRequest(ctx, token); err != nil {
			return entities.Subscriber{}, err
		}

		return entities.Subscriber{}, apperr.New(http.StatusGone, "Ссылка устарела, подпишитесь заново")
	}

	subscriber, err := s.repository.Confirm(ctx, token)

	return subscriber, explainToken(err)
}

func (s *service) Unsubscribe(ctx context.Context, token string) (string, error) {
	email, err := s.repository.Unsubscribe(ctx, token)

	return email, explainToken(err)
}

func (s *service) SendDigest(ctx context.Context, digest Digest) (Delivery, error) {
	recipients, err := s.repository.GetRecipients(ctx)
	if err != nil {
		return Delivery{}, err
	}

	// A client that leaves must not stop the digest in the middle: nobody would know who has got it.
	ctx = context.WithoutCancel(ctx)

	var (
		sent   atomic.Int64
		active sync.WaitGroup
	)

	slots := make(chan struct{}, maxParallelLetters)
	deadline := time.Now().Add(digestTimeout)

	for i, recipient := range recipients {
		slots <- struct{}{}

		// Letters on their way are not cancelled: the mail server may have accepted them already.
		if time.Now().After(deadline) {
			s.logger.Error("The digest ran out of time", zap.Int("not_sent", len(recipients)-i))

			break
		}

		active.Go(func() {
			defer func() { <-slots }()

			if err := s.mailer.Send(ctx, s.newDigestLetter(digest, recipient)); err != nil {
				s.logger.Warn("A digest letter is not sent",
					zap.String("subscriber_id", recipient.ID),
					zap.String("error", withoutAddress(err, recipient.Email)),
				)

				return
			}

			sent.Add(1)
		})
	}

	active.Wait()

	return Delivery{Sent: int(sent.Load()), Failed: len(recipients) - int(sent.Load())}, nil
}

func explainToken(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return apperr.NotFound(messageWrongLink)
	}

	return err
}

// withoutAddress prepares an error for the log: mail servers repeat the address in their answers.
func withoutAddress(err error, email string) string {
	return strings.ReplaceAll(err.Error(), email, "<address>")
}
