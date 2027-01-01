package dogs

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbot"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// DogsTelegramWebhookPostHandler passes a message of a person to the bot.
type DogsTelegramWebhookPostHandler struct {
	botService dogsbot.Service
	secret     string
}

// NewDogsTelegramWebhookPostHandler creates the handler.
func NewDogsTelegramWebhookPostHandler(botService dogsbot.Service, secret string) *DogsTelegramWebhookPostHandler {
	return &DogsTelegramWebhookPostHandler{botService: botService, secret: secret}
}

// Process handles POST /api/dogs/telegram/webhook.
func (h *DogsTelegramWebhookPostHandler) Process(
	ctx context.Context,
	request api.DogsTelegramWebhookPostRequestObject,
) (api.DogsTelegramWebhookPostResponseObject, error) {
	// Without a secret anybody could send a message in the name of a client and get the personal link.
	if h.secret == "" || !equal(utils.Value(request.Params.XTelegramBotApiSecretToken), h.secret) {
		return nil, apperr.Unauthorized(apperr.MessageUnauthorized)
	}

	if message := request.Body.Message; message != nil && message.Chat != nil {
		err := h.botService.Answer(ctx, dogsbot.Message{
			ChatID:   message.Chat.Id,
			ChatType: utils.Value(message.Chat.Type),
			SenderID: utils.Value(message.From).Id,
			Text:     utils.Value(message.Text),
		})
		if err != nil {
			return nil, err
		}
	}

	return api.DogsTelegramWebhookPost200JSONResponse{Success: true}, nil
}
