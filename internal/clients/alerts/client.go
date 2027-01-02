// Package alerts sends warnings about the service to its owner in Telegram.
package alerts

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/rest"
)

const timeout = 5 * time.Second

//go:generate go tool mockgen -source=client.go -destination=mocks/client.go -package=mocks

// Client sends warnings.
type Client interface {
	IsConfigured() bool
	// Send returns nil only when Telegram has confirmed the message.
	Send(ctx context.Context, text string) error
}

type client struct {
	http     *rest.Client
	botToken string
	chatID   string
}

// New creates the client. Without a token or a chat it is not configured.
func New(baseURL, botToken, chatID string) Client {
	return &client{http: rest.New("telegram alerts", baseURL, timeout).WithoutRedirects(), botToken: botToken, chatID: chatID}
}

func (c *client) IsConfigured() bool {
	return c.botToken != "" && c.chatID != ""
}

func (c *client) Send(ctx context.Context, text string) error {
	answer, err := rest.DoJSON[struct {
		OK bool `json:"ok"`
	}](ctx, c.http, rest.Request{
		Method: http.MethodPost,
		Path:   "/bot" + c.botToken + "/sendMessage",
		JSON:   map[string]string{"chat_id": c.chatID, "text": text},
	})
	if err != nil {
		return err
	}

	if !answer.OK {
		return errors.New("telegram alerts: the message was not accepted")
	}

	return nil
}
