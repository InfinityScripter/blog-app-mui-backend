package dogsnotifier_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	telegrammocks "github.com/InfinityScripter/blog-app-mui-backend/internal/clients/telegram/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/webpush"
	webpushmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/clients/webpush/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	dogsmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/dogs/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsmessages"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsnotifier"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/mailer"
	mailermocks "github.com/InfinityScripter/blog-app-mui-backend/internal/services/mailer/mocks"
)

var errBroken = errors.New("broken")

type NotifierSuite struct {
	suite.Suite

	repository *dogsmocks.MockRepository
	mailer     *mailermocks.MockService
	telegram   *telegrammocks.MockClient
	webPush    *webpushmocks.MockClient
	service    dogsnotifier.Service
	booking    entities.DogsBooking
}

func TestNotifier(t *testing.T) {
	suite.Run(t, new(NotifierSuite))
}

func (s *NotifierSuite) SetupTest() {
	controller := gomock.NewController(s.T())
	s.repository = dogsmocks.NewMockRepository(controller)
	s.mailer = mailermocks.NewMockService(controller)
	s.telegram = telegrammocks.NewMockClient(controller)
	s.webPush = webpushmocks.NewMockClient(controller)

	options := config.Dogs{SiteURL: "https://teacher.dog", Timezone: "Asia/Yekaterinburg"}
	messages, err := dogsmessages.New(options, zap.NewNop())
	s.Require().NoError(err)

	s.service = dogsnotifier.New(dogsnotifier.Options{
		Repository:   s.repository,
		Messages:     messages,
		Mailer:       s.mailer,
		Telegram:     s.telegram,
		WebPush:      s.webPush,
		OwnerChatIDs: "111, 222,",
		Logger:       zap.NewNop(),
	})
	s.booking = entities.DogsBooking{
		ID:                   "b-1",
		Status:               entities.DogsBookingConfirmed,
		ClientID:             "anna",
		ClientEmail:          new("anna@example.com"),
		ClientTelegramUserID: new("501"),
		StartsAt:             time.Now().Add(time.Hour),
	}
}

func (s *NotifierSuite) configure(isConfigured bool) {
	s.mailer.EXPECT().IsConfigured().Return(isConfigured).AnyTimes()
	s.telegram.EXPECT().IsConfigured().Return(isConfigured).AnyTimes()
	s.webPush.EXPECT().IsConfigured().Return(isConfigured).AnyTimes()
}

// The request has ended and one chat is broken, all the others still get their messages.
func (s *NotifierSuite) TestBookingCreatedReachesEverybody() {
	ctx, cancel := context.WithCancel(s.T().Context())
	cancel()
	s.configure(true)
	s.telegram.EXPECT().SendMessage(gomock.Any(), "111", gomock.Any()).Return(errBroken)

	for _, chatID := range []string{"222", "501"} {
		s.telegram.EXPECT().SendMessage(gomock.Any(), chatID, gomock.Any()).
			DoAndReturn(func(ctx context.Context, _, _ string, _ ...any) error { return ctx.Err() })
	}

	s.mailer.EXPECT().Send(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, letter mailer.Letter) error {
		s.Equal("anna@example.com", letter.To)

		return ctx.Err()
	})

	s.service.BookingCreated(ctx, s.booking)
	s.service.Wait()
}

func (s *NotifierSuite) TestClientWithoutContacts() {
	s.booking.ClientEmail = nil
	s.booking.ClientTelegramUserID = nil
	s.configure(true)
	s.repository.EXPECT().GetSubscriptions(gomock.Any(), "anna").Return(nil, nil)

	s.service.Remind(s.T().Context(), s.booking)
}

// A claimed reminder is never sent again, so the shutdown must wait for it.
func (s *NotifierSuite) TestWaitCoversReminders() {
	synctest.Test(s.T(), func(t *testing.T) {
		const sending = 20 * time.Second

		s.configure(true)
		s.booking.ClientTelegramUserID = nil
		s.repository.EXPECT().GetSubscriptions(gomock.Any(), "anna").Return(nil, nil)
		s.mailer.EXPECT().Send(gomock.Any(), gomock.Any()).DoAndReturn(func(context.Context, mailer.Letter) error {
			time.Sleep(sending)

			return nil
		})

		start := time.Now()

		go s.service.Remind(t.Context(), s.booking)

		synctest.Wait()
		s.service.Wait()

		assert.Equal(t, sending, time.Since(start))
	})
}

func (s *NotifierSuite) TestNothingIsConfigured() {
	s.configure(false)

	s.service.BookingCancelled(s.T().Context(), s.booking)
	s.service.Wait()
}

func (s *NotifierSuite) TestDeadSubscriptionIsDeleted() {
	s.configure(true)
	s.booking.ClientEmail = nil
	s.booking.ClientTelegramUserID = nil

	dead, alive := entities.DogsPushSubscription{Endpoint: "dead"}, entities.DogsPushSubscription{Endpoint: "alive"}

	s.repository.EXPECT().GetSubscriptions(gomock.Any(), "anna").Return([]entities.DogsPushSubscription{dead, alive}, nil)
	s.webPush.EXPECT().Send(gomock.Any(), dead, gomock.Any()).Return(webpush.ErrGone)
	s.repository.EXPECT().DeleteSubscription(gomock.Any(), "dead").Return(nil)
	s.webPush.EXPECT().Send(gomock.Any(), alive, gomock.Any()).
		DoAndReturn(func(_ context.Context, _ entities.DogsPushSubscription, message []byte) error {
			var push map[string]string

			require.NoError(s.T(), json.Unmarshal(message, &push))
			assert.Equal(s.T(), "✅ Заявка подтверждена", push["title"])

			return nil
		})

	s.service.StatusChanged(s.T().Context(), s.booking)
	s.service.Wait()
}
