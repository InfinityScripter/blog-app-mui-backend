// Package webpush sends notifications to browsers through their push services.
package webpush

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/SherClockHolmes/webpush-go"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const (
	timeout = 15 * time.Second
	// keepFor is how long a push service keeps the message for a browser that is offline.
	keepFor        = 4 * 7 * 24 * time.Hour
	defaultSubject = "admin@example.com"
)

// ErrGone means that the browser cancelled the subscription and it will never work again.
var ErrGone = errors.New("the push subscription is gone")

//go:generate go tool mockgen -source=client.go -destination=mocks/client.go -package=mocks

// Client sends notifications.
type Client interface {
	// IsConfigured reports whether the service has its pair of keys.
	IsConfigured() bool
	// Send encrypts the message for the browser. It returns ErrGone for a dead subscription.
	Send(ctx context.Context, subscription entities.DogsPushSubscription, message []byte) error
}

type client struct {
	publicKey  string
	privateKey string
	subject    string
	http       *http.Client
}

// New creates the client.
func New(options config.Dogs) Client {
	// The library adds "mailto:" to an e-mail address itself.
	subject := strings.TrimPrefix(options.VAPIDSubject, "mailto:")

	return &client{
		publicKey:  options.VAPIDPublicKey,
		privateKey: options.VAPIDPrivateKey,
		subject:    cmp.Or(subject, defaultSubject),
		http: &http.Client{
			Timeout: timeout,
			// The address comes from a visitor. A redirect could lead to a program inside the server.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

func (c *client) IsConfigured() bool {
	return c.publicKey != "" && c.privateKey != ""
}

func (c *client) Send(ctx context.Context, subscription entities.DogsPushSubscription, message []byte) error {
	answer, err := webpush.SendNotificationWithContext(ctx, message, &webpush.Subscription{
		Endpoint: subscription.Endpoint,
		Keys:     webpush.Keys{P256dh: subscription.P256dh, Auth: subscription.Auth},
	}, &webpush.Options{
		HTTPClient:      c.http,
		Subscriber:      c.subject,
		TTL:             int(keepFor.Seconds()),
		VAPIDPublicKey:  c.publicKey,
		VAPIDPrivateKey: c.privateKey,
	})
	if err != nil {
		// The address is a secret of the browser, it must not get into a log.
		if urlError, ok := errors.AsType[*url.Error](err); ok {
			err = urlError.Err
		}

		return fmt.Errorf("web push: %w", err)
	}

	defer func() { _ = answer.Body.Close() }()

	switch {
	case answer.StatusCode == http.StatusNotFound || answer.StatusCode == http.StatusGone:
		return ErrGone
	case answer.StatusCode < http.StatusOK || answer.StatusCode >= http.StatusMultipleChoices:
		return fmt.Errorf("web push: the push service answered with status %d", answer.StatusCode)
	default:
		return nil
	}
}
