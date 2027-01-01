// Package telegram sends messages of a Telegram bot.
package telegram

import (
	"context"
	"net/http"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/rest"
)

const timeout = 15 * time.Second

//go:generate go tool mockgen -source=client.go -destination=mocks/client.go -package=mocks

// Client is one bot.
type Client interface {
	// IsConfigured reports whether the bot has a token. Without it every message fails.
	IsConfigured() bool
	// SendMessage sends plain text. Every button takes its own line under the message.
	SendMessage(ctx context.Context, chatID, text string, buttons ...Button) error
}

// Button opens a link.
type Button struct {
	Text string `json:"text"`
	URL  string `json:"url"`
}

type message struct {
	ChatID      string       `json:"chat_id"`
	Text        string       `json:"text"`
	ReplyMarkup *replyMarkup `json:"reply_markup,omitempty"`
}

type replyMarkup struct {
	InlineKeyboard [][]Button `json:"inline_keyboard"`
}

type client struct {
	token string
	rest  *rest.Client
}

// New creates the client.
func New(baseURL, token string) Client {
	return &client{token: token, rest: rest.New("telegram", baseURL, timeout)}
}

func (c *client) IsConfigured() bool {
	return c.token != ""
}

func (c *client) SendMessage(ctx context.Context, chatID, text string, buttons ...Button) error {
	body := message{ChatID: chatID, Text: text}

	if len(buttons) > 0 {
		body.ReplyMarkup = &replyMarkup{}

		for _, button := range buttons {
			body.ReplyMarkup.InlineKeyboard = append(body.ReplyMarkup.InlineKeyboard, []Button{button})
		}
	}

	_, err := c.rest.Do(ctx, rest.Request{Method: http.MethodPost, Path: "/bot" + c.token + "/sendMessage", JSON: body})

	return err
}
