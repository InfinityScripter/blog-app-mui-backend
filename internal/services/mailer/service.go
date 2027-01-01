// Package mailer sends letters through SMTP.
package mailer

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/wneessen/go-mail"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
)

const (
	sendTimeout = 30 * time.Second
	// implicitTLSPort is encrypted from the first byte. On any other port the client asks for TLS after the greeting.
	implicitTLSPort = 465
)

// ErrNotConfigured means that the service has no SMTP account.
var ErrNotConfigured = errors.New("mailer is not configured")

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service sends letters.
type Service interface {
	IsConfigured() bool
	// Send returns ErrNotConfigured when there is no SMTP account.
	Send(ctx context.Context, letter Letter) error
}

// Letter is one message to one person.
type Letter struct {
	// SenderName is the name next to our address.
	SenderName string
	To         string
	Subject    string
	HTML       string
	// Text is an optional version without markup.
	Text string
}

type service struct {
	options config.Mailer
}

// New creates the service.
func New(options config.Mailer) Service {
	return &service{options: options}
}

func (s *service) IsConfigured() bool {
	return s.options.User != "" && s.options.Password != ""
}

func (s *service) Send(ctx context.Context, letter Letter) error {
	if !s.IsConfigured() {
		return ErrNotConfigured
	}

	message, err := s.compose(letter)
	if err != nil {
		return fmt.Errorf("mailer: compose letter: %w", err)
	}

	client, err := s.connect()
	if err != nil {
		return fmt.Errorf("mailer: create client: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()

	if err = client.DialAndSendWithContext(ctx, message); err != nil {
		return fmt.Errorf("mailer: send letter: %w", withoutAddresses(err))
	}

	return nil
}

// withoutAddresses keeps the step and the code of a refusal. The full text names the recipient, and it goes to the log.
func withoutAddresses(err error) error {
	refusal, ok := errors.AsType[*mail.SendError](err)
	if !ok {
		return err
	}

	return fmt.Errorf("%s: SMTP code %d", refusal.Reason, refusal.ErrorCode())
}

func (s *service) compose(letter Letter) (*mail.Msg, error) {
	message := mail.NewMsg()

	if err := message.FromFormat(letter.SenderName, s.options.User); err != nil {
		return nil, err
	}

	// The error of the library has the address in its text.
	if message.To(letter.To) != nil {
		return nil, errors.New("wrong address of the recipient")
	}

	message.Subject(letter.Subject)

	if letter.Text == "" {
		message.SetBodyString(mail.TypeTextHTML, letter.HTML)

		return message, nil
	}

	message.SetBodyString(mail.TypeTextPlain, letter.Text)
	message.AddAlternativeString(mail.TypeTextHTML, letter.HTML)

	return message, nil
}

func (s *service) connect() (*mail.Client, error) {
	options := []mail.Option{
		mail.WithPort(s.options.Port),
		mail.WithTLSPortPolicy(mail.TLSMandatory),
		mail.WithSMTPAuth(mail.SMTPAuthPlain),
		mail.WithUsername(s.options.User),
		mail.WithPassword(s.options.Password),
	}

	if s.options.Port == implicitTLSPort {
		options = append(options, mail.WithSSL())
	}

	if !s.options.RequireTLS {
		options = []mail.Option{mail.WithPort(s.options.Port), mail.WithTLSPolicy(mail.NoTLS)}
	}

	return mail.NewClient(s.options.Host, options...)
}
