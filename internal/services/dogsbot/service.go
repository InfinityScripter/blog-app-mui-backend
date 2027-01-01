// Package dogsbot answers people in the Telegram bot of teacher.dog.
package dogsbot

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/telegram"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	dogsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsmessages"
)

const chatTypePrivate = "private"

// Service answers messages.
type Service interface {
	// Answer fails only when a repeated attempt can help: Telegram or the database does not respond.
	Answer(ctx context.Context, message Message) error
}

// Message is a text that somebody sent to the bot.
type Message struct {
	ChatID int64
	// ChatType is "private", "group" and so on. It may be empty.
	ChatType string
	// SenderID is zero when Telegram does not name the sender.
	SenderID int64
	Text     string
}

type service struct {
	repository dogsrepo.Repository
	messages   *dogsmessages.Composer
	telegram   telegram.Client
	logger     *zap.Logger
}

// New creates the service.
func New(
	repository dogsrepo.Repository,
	messages *dogsmessages.Composer,
	client telegram.Client,
	logger *zap.Logger,
) Service {
	return &service{repository: repository, messages: messages, telegram: client, logger: logger}
}

func (s *service) Answer(ctx context.Context, message Message) error {
	text := strings.TrimSpace(message.Text)

	if token, ok := strings.CutPrefix(text, "/start "); ok {
		return s.link(ctx, message, strings.TrimSpace(token))
	}

	switch text {
	case "/my", "Мои заявки":
		return s.sendPortal(ctx, message)
	case "/contacts", "Контакты":
		return s.reply(ctx, message, s.messages.BotContacts(), s.menu(ctx, message)...)
	case "":
		return nil
	default:
		return s.reply(ctx, message, dogsmessages.BotGreeting, s.menu(ctx, message)...)
	}
}

// link connects the Telegram account with the client whose personal link the person has opened.
func (s *service) link(ctx context.Context, message Message, accessToken string) error {
	if !message.isPrivate() {
		return s.reply(ctx, message, dogsmessages.BotLinkIsPrivate)
	}

	client, err := s.repository.LinkTelegram(ctx, accessToken, message.sender())
	if errors.Is(err, repositories.ErrNotFound) || errors.Is(err, repositories.ErrDuplicate) {
		return s.reply(ctx, message, dogsmessages.BotLinkFailed, s.messages.BotMenu("")...)
	}

	if err != nil {
		return err
	}

	return s.reply(ctx, message, dogsmessages.BotLinked, s.messages.BotMenu(client.AccessToken)...)
}

func (s *service) sendPortal(ctx context.Context, message Message) error {
	client, err := s.repository.GetClientByTelegramID(ctx, message.sender())
	if errors.Is(err, repositories.ErrNotFound) {
		return s.reply(ctx, message, dogsmessages.BotNoClient, s.messages.BotMenu("")...)
	}

	if err != nil {
		return err
	}

	if !message.isPrivate() {
		return s.reply(ctx, message, dogsmessages.BotPortalIsPrivate)
	}

	return s.reply(ctx, message, s.messages.BotPortal(client.AccessToken))
}

// menu leads a known client to the personal page. In a group everybody would see that link, so a group gets the common menu.
func (s *service) menu(ctx context.Context, message Message) []telegram.Button {
	if !message.isPrivate() {
		return s.messages.BotMenu("")
	}

	client, err := s.repository.GetClientByTelegramID(ctx, message.sender())
	if err != nil && !errors.Is(err, repositories.ErrNotFound) {
		s.logger.Warn("The bot answers without the personal link", zap.Error(err))
	}

	return s.messages.BotMenu(client.AccessToken)
}

func (s *service) reply(ctx context.Context, message Message, text string, buttons ...telegram.Button) error {
	err := s.telegram.SendMessage(ctx, strconv.FormatInt(message.ChatID, 10), text, buttons...)
	if err != nil {
		s.logger.Warn("The bot cannot answer", zap.Error(err))

		return apperr.Unavailable("Telegram API request failed")
	}

	return nil
}

// isPrivate reports whether only the sender reads the chat. The id of a private chat is the id of the person.
func (m Message) isPrivate() bool {
	if m.ChatType != "" {
		return m.ChatType == chatTypePrivate
	}

	return m.SenderID == 0 || m.SenderID == m.ChatID
}

func (m Message) sender() string {
	if m.SenderID == 0 {
		return strconv.FormatInt(m.ChatID, 10)
	}

	return strconv.FormatInt(m.SenderID, 10)
}
