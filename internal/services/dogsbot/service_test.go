package dogsbot_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	telegrammocks "github.com/InfinityScripter/blog-app-mui-backend/internal/clients/telegram/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	dogsmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/dogs/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbot"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsmessages"
)

// Telegram does not always name the type of the chat. The personal link must not get into a group even then.
func TestPersonalLinkOnlyInPrivateChat(t *testing.T) {
	const (
		personal = "Ваши заявки: https://teacher.dog/booking/client/token"
		refusal  = "Личная ссылка на заявки приходит в личные сообщения — напишите мне."
	)

	tests := map[string]struct {
		message dogsbot.Message
		chatID  string
		answer  string
	}{
		"private":               {dogsbot.Message{ChatID: 501, ChatType: "private", SenderID: 501}, "501", personal},
		"no type, same id":      {dogsbot.Message{ChatID: 501, SenderID: 501}, "501", personal},
		"no type and no sender": {dogsbot.Message{ChatID: 501}, "501", personal},
		"no type, other id":     {dogsbot.Message{ChatID: -100, SenderID: 501}, "-100", refusal},
		"supergroup":            {dogsbot.Message{ChatID: -100, ChatType: "supergroup", SenderID: 501}, "-100", refusal},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			controller := gomock.NewController(t)
			repository := dogsmocks.NewMockRepository(controller)
			client := telegrammocks.NewMockClient(controller)

			messages, err := dogsmessages.New(config.Dogs{SiteURL: "https://teacher.dog", Timezone: "UTC"}, zap.NewNop())
			require.NoError(t, err)

			repository.EXPECT().GetClientByTelegramID(gomock.Any(), "501").Return(entities.DogsClient{AccessToken: "token"}, nil)
			client.EXPECT().SendMessage(gomock.Any(), test.chatID, test.answer)

			test.message.Text = "/my"

			require.NoError(t, dogsbot.New(repository, messages, client, zap.NewNop()).Answer(t.Context(), test.message))
		})
	}
}
