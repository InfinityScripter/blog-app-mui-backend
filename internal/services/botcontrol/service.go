// Package botcontrol talks to the control server of the news bot.
package botcontrol

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/rest"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const (
	timeout = 8 * time.Second
	// defaultValidation is what the bot does with a new model when it does not say it.
	defaultValidation = "pinged"
)

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service controls the news bot. A bot that does not answer is a 503, the log has the reason.
// SetModel and SetMock go on when the client leaves: the bot may have applied the command already, and the caller must know it.
type Service interface {
	// GetStatus never fails because of a silent bot, it returns IsAlive false.
	GetStatus(ctx context.Context) (entities.BotStatus, error)
	GetProviders(ctx context.Context) ([]entities.BotProvider, error)
	GetModels(ctx context.Context, provider string) ([]entities.BotModel, error)
	GetModelsHealth(ctx context.Context) (entities.BotModelsHealth, error)
	// SetModel returns how the bot checked the model.
	SetModel(ctx context.Context, provider, model string) (string, error)
	// SetMock returns the new state of the fake model.
	SetMock(ctx context.Context, enabled bool) (bool, error)
}

type service struct {
	options config.Client
	client  *rest.Client
	logger  *zap.Logger
}

// New creates the service.
func New(options config.Client, logger *zap.Logger) Service {
	return &service{options: options, client: rest.New("bot control", options.BaseURL, timeout), logger: logger}
}

func (s *service) GetStatus(ctx context.Context) (entities.BotStatus, error) {
	status, err := call[entities.BotStatus](ctx, s, rest.Request{Path: "/control/status"})
	if failure, ok := errors.AsType[*apperr.Error](err); ok && failure.Status == http.StatusServiceUnavailable {
		return entities.BotStatus{}, nil
	}

	status.IsAlive = err == nil

	return status, err
}

func (s *service) GetProviders(ctx context.Context) ([]entities.BotProvider, error) {
	answer, err := call[struct {
		Providers []entities.BotProvider `json:"providers"`
	}](ctx, s, rest.Request{Path: "/control/providers"})

	return answer.Providers, err
}

func (s *service) GetModels(ctx context.Context, provider string) ([]entities.BotModel, error) {
	answer, err := call[struct {
		Models []entities.BotModel `json:"models"`
	}](ctx, s, rest.Request{Path: "/control/models", Query: url.Values{"provider": {provider}}})

	return answer.Models, err
}

func (s *service) GetModelsHealth(ctx context.Context) (entities.BotModelsHealth, error) {
	return call[entities.BotModelsHealth](ctx, s, rest.Request{Path: "/control/models/health"})
}

func (s *service) SetModel(ctx context.Context, provider, model string) (string, error) {
	answer, err := call[struct {
		Validation *string `json:"validation"`
	}](context.WithoutCancel(ctx), s, rest.Request{
		Method: http.MethodPost,
		Path:   "/control/model",
		JSON:   map[string]string{"provider": provider, "model": model},
	})
	if err != nil {
		return "", err
	}

	if answer.Validation == nil {
		return defaultValidation, nil
	}

	return *answer.Validation, nil
}

func (s *service) SetMock(ctx context.Context, enabled bool) (bool, error) {
	answer, err := call[struct {
		IsMockEnabled *bool `json:"isMockEnabled"`
	}](context.WithoutCancel(ctx), s, rest.Request{
		Method: http.MethodPost,
		Path:   "/control/mock",
		JSON:   map[string]bool{"enabled": enabled},
	})
	if err != nil {
		return false, err
	}

	if answer.IsMockEnabled == nil {
		return enabled, nil
	}

	return *answer.IsMockEnabled, nil
}

// call sends the request with the token of the bot and translates failures for the admin.
func call[T any](ctx context.Context, s *service, request rest.Request) (T, error) {
	var result T

	if s.options.BaseURL == "" {
		return result, apperr.Unavailable("Бот не настроен (BOT_CONTROL_URL)")
	}

	if s.options.APIKey == "" {
		return result, apperr.Unavailable("Бот не настроен (BOT_CONTROL_TOKEN)")
	}

	request.Header = http.Header{"Authorization": {"Bearer " + s.options.APIKey}}

	response, err := s.client.Do(ctx, request)
	if refusal, ok := errors.AsType[*rest.StatusError](err); ok {
		return result, translate(refusal)
	}

	if err != nil {
		s.logger.Warn("The bot does not answer", zap.String("path", request.Path), zap.Error(err))

		return result, apperr.Unavailable("Бот недоступен")
	}

	// The bot is released separately. What it does not say, or says in another form, stays empty and does not break the page.
	_ = json.Unmarshal(response.Body, &result)

	return result, nil
}

// translate keeps a 400: the admin chose something wrong. Any other status means that the bot is broken.
func translate(refusal *rest.StatusError) error {
	var answer struct {
		Error string `json:"error"`
	}

	if err := json.Unmarshal(refusal.Body, &answer); err != nil || answer.Error == "" {
		answer.Error = fmt.Sprintf("Бот ответил %d", refusal.Status)
	}

	if refusal.Status == http.StatusBadRequest {
		return apperr.BadRequest(answer.Error)
	}

	return apperr.Unavailable(answer.Error)
}
