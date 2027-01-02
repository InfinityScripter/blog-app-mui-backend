// Package dogsnotifier tells clients and the trainer about bookings by e-mail, in Telegram and in the browser.
package dogsnotifier

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/telegram"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/webpush"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	dogsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsmessages"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/mailer"
)

// sendTimeout limits one channel, so a silent mail server cannot hold the shutdown.
const sendTimeout = 40 * time.Second

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service sends notifications. A channel that fails or is not configured never stops the others,
// and the caller never sees a failure: the booking itself is already saved.
// All methods except Remind and Wait return at once and send in the background.
type Service interface {
	BookingCreated(ctx context.Context, booking entities.DogsBooking)
	// BookingCancelled is for a cancellation by the client, so the trainer hears about it too.
	BookingCancelled(ctx context.Context, booking entities.DogsBooking)
	StatusChanged(ctx context.Context, booking entities.DogsBooking)
	// Remind returns when all channels are done.
	Remind(ctx context.Context, booking entities.DogsBooking)
	// Wait returns when all notifications are sent, reminders too.
	Wait()
}

// Options has everything that the notifications need.
type Options struct {
	Repository dogsrepo.Repository
	Messages   *dogsmessages.Composer
	Mailer     mailer.Service
	Telegram   telegram.Client
	WebPush    webpush.Client
	// OwnerChatIDs are Telegram chats of the trainer, separated by commas.
	OwnerChatIDs string
	Logger       *zap.Logger
}

type service struct {
	options    Options
	owners     []string
	background sync.WaitGroup
}

// channel sends one notification in one way.
type channel struct {
	name string
	send func(ctx context.Context) error
}

// New creates the service.
func New(options Options) Service {
	var owners []string

	for id := range strings.SplitSeq(options.OwnerChatIDs, ",") {
		if id = strings.TrimSpace(id); id != "" {
			owners = append(owners, id)
		}
	}

	return &service{options: options, owners: owners}
}

func (s *service) BookingCreated(ctx context.Context, booking entities.DogsBooking) {
	messages := s.options.Messages

	s.start(ctx, booking, &s.background,
		s.toOwner(messages.OwnerNewBooking(booking)),
		s.toClient(booking, messages.ClientReceived(booking)),
		s.letter(booking, messages.ReceivedLetter),
	)
}

func (s *service) BookingCancelled(ctx context.Context, booking entities.DogsBooking) {
	s.start(ctx, booking, &s.background, s.toOwner(s.options.Messages.OwnerBookingCancelled(booking)))
	s.StatusChanged(ctx, booking)
}

func (s *service) StatusChanged(ctx context.Context, booking entities.DogsBooking) {
	messages := s.options.Messages

	s.start(ctx, booking, &s.background,
		s.toClient(booking, messages.ClientStatus(booking)),
		s.letter(booking, messages.StatusLetter),
		s.push(booking, messages.StatusPush(booking)),
	)
}

func (s *service) Remind(ctx context.Context, booking entities.DogsBooking) {
	// A claimed reminder is never sent again, so the shutdown waits for it even when the request is already cut off.
	s.background.Add(1)
	defer s.background.Done()

	var group sync.WaitGroup

	messages, now := s.options.Messages, time.Now()

	s.start(ctx, booking, &group,
		s.toClient(booking, messages.ClientReminder(booking, now)),
		s.letter(booking, func(booking entities.DogsBooking) (mailer.Letter, error) {
			return messages.ReminderLetter(booking, now)
		}),
		s.push(booking, messages.ReminderPush(booking, now)),
	)
	group.Wait()
}

func (s *service) Wait() {
	s.background.Wait()
}

// start runs every channel in its own goroutine. The end of the request does not stop them.
func (s *service) start(ctx context.Context, booking entities.DogsBooking, group *sync.WaitGroup, channels ...channel) {
	for _, item := range channels {
		group.Go(func() {
			ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), sendTimeout)
			defer cancel()

			if err := item.send(ctx); err != nil {
				s.options.Logger.Warn("A notification failed",
					zap.String("channel", item.name), zap.String("booking", booking.ID), zap.Error(err))
			}
		})
	}
}

func (s *service) toOwner(text string) channel {
	return channel{name: "owner telegram", send: func(ctx context.Context) error {
		if !s.options.Telegram.IsConfigured() {
			return nil
		}

		failures := make([]error, 0, len(s.owners))
		for _, chatID := range s.owners {
			failures = append(failures, s.options.Telegram.SendMessage(ctx, chatID, text))
		}

		return errors.Join(failures...)
	}}
}

// toClient works only after the client has linked Telegram to the personal page.
func (s *service) toClient(booking entities.DogsBooking, text string) channel {
	return channel{name: "client telegram", send: func(ctx context.Context) error {
		if booking.ClientTelegramUserID == nil || !s.options.Telegram.IsConfigured() {
			return nil
		}

		return s.options.Telegram.SendMessage(ctx, *booking.ClientTelegramUserID, text)
	}}
}

func (s *service) letter(booking entities.DogsBooking, compose func(entities.DogsBooking) (mailer.Letter, error)) channel {
	return channel{name: "client e-mail", send: func(ctx context.Context) error {
		if booking.ClientEmail == nil || !s.options.Mailer.IsConfigured() {
			return nil
		}

		letter, err := compose(booking)
		if err != nil {
			return err
		}

		return s.options.Mailer.Send(ctx, letter)
	}}
}

func (s *service) push(booking entities.DogsBooking, notification dogsmessages.Push) channel {
	return channel{name: "client web push", send: func(ctx context.Context) error {
		if !s.options.WebPush.IsConfigured() {
			return nil
		}

		message, err := json.Marshal(notification)
		if err != nil {
			return err
		}

		subscriptions, err := s.options.Repository.GetSubscriptions(ctx, booking.ClientID)
		if err != nil {
			return err
		}

		failures := make([]error, 0, len(subscriptions))
		for _, subscription := range subscriptions {
			failures = append(failures, s.pushToBrowser(ctx, subscription, message))
		}

		return errors.Join(failures...)
	}}
}

func (s *service) pushToBrowser(ctx context.Context, subscription entities.DogsPushSubscription, message []byte) error {
	err := s.options.WebPush.Send(ctx, subscription, message)
	if errors.Is(err, webpush.ErrGone) {
		return s.options.Repository.DeleteSubscription(ctx, subscription.Endpoint)
	}

	return err
}
