package newsletter

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/newsletter/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/mailer"
	mailermocks "github.com/InfinityScripter/blog-app-mui-backend/internal/services/mailer/mocks"
)

const email = "reader@example.com"

func TestService(t *testing.T) {
	suite.Run(t, new(serviceSuite))
}

type serviceSuite struct {
	suite.Suite

	repository *mocks.MockRepository
	mailer     *mailermocks.MockService
	logs       *observer.ObservedLogs
	service    Service
}

func (s *serviceSuite) SetupTest() {
	controller := gomock.NewController(s.T())
	core, logs := observer.New(zap.InfoLevel)

	s.repository = mocks.NewMockRepository(controller)
	s.mailer = mailermocks.NewMockService(controller)
	s.logs = logs
	s.service = New(s.repository, s.mailer, "https://site.example", zap.New(core))
}

func (s *serviceSuite) TestSubscribe_LetterHasTheSavedToken() {
	// arrange
	var (
		saved  entities.SubscriptionRequest
		letter mailer.Letter
	)

	s.repository.EXPECT().DeleteExpiredRequests(gomock.Any()).Return(nil)
	s.repository.EXPECT().SaveRequest(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, request entities.SubscriptionRequest) (entities.Subscriber, error) {
			saved = request

			return entities.Subscriber{ID: request.ID, Status: entities.SubscriberPending}, nil
		})
	s.mailer.EXPECT().Send(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, sent mailer.Letter) error {
			letter = sent

			return nil
		})

	// act
	_, err := s.service.Subscribe(s.T().Context(), email, "2026-07-22")

	// assert
	s.Require().NoError(err)
	s.Require().WithinDuration(time.Now().Add(24*time.Hour), saved.ConfirmExpiresAt, time.Minute)
	s.Require().Equal(email, letter.To)

	link := "https://site.example/newsletter/confirm/?token=" + saved.ConfirmToken
	s.Require().Equal(2, strings.Count(letter.HTML, link))
}

func (s *serviceSuite) TestSubscribe_ConfirmedAddressGetsNoLetter() {
	s.repository.EXPECT().DeleteExpiredRequests(gomock.Any()).Return(nil)
	s.repository.EXPECT().SaveRequest(gomock.Any(), gomock.Any()).
		Return(entities.Subscriber{Status: entities.SubscriberConfirmed}, nil)

	_, err := s.service.Subscribe(s.T().Context(), email, "2026-07-22")

	s.Require().Equal(apperr.Conflict("Вы уже подписаны"), err)
}

func (s *serviceSuite) TestSubscribe_RefusedLetterIsAnErrorWithoutAddress() {
	s.repository.EXPECT().DeleteExpiredRequests(gomock.Any()).Return(nil)
	s.repository.EXPECT().SaveRequest(gomock.Any(), gomock.Any()).Return(entities.Subscriber{}, nil)
	s.mailer.EXPECT().Send(gomock.Any(), gomock.Any()).Return(fmt.Errorf("550 <%s> unknown", email))

	_, err := s.service.Subscribe(s.T().Context(), email, "2026-07-22")

	s.Require().EqualError(err, "newsletter: send confirmation: 550 <<address>> unknown")
}

func (s *serviceSuite) TestConfirm() {
	wrongLink := apperr.NotFound("Ссылка недействительна")
	future := new(time.Now().Add(time.Minute))

	cases := []struct {
		name    string
		prepare func()
		want    error
	}{
		{
			name: "in time",
			prepare: func() {
				s.repository.EXPECT().GetConfirmExpiration(gomock.Any(), "token").Return(future, nil)
				s.repository.EXPECT().Confirm(gomock.Any(), "token").Return(entities.Subscriber{}, nil)
			},
		},
		{
			name: "expired",
			prepare: func() {
				s.repository.EXPECT().GetConfirmExpiration(gomock.Any(), "token").Return(new(time.Now().Add(-time.Minute)), nil)
				s.repository.EXPECT().DeleteRequest(gomock.Any(), "token").Return(nil)
			},
			want: apperr.New(410, "Ссылка устарела, подпишитесь заново"),
		},
		{
			name: "unknown",
			prepare: func() {
				s.repository.EXPECT().GetConfirmExpiration(gomock.Any(), "token").Return(nil, repositories.ErrNotFound)
			},
			want: wrongLink,
		},
		{
			name: "used by a second click at the same moment",
			prepare: func() {
				s.repository.EXPECT().GetConfirmExpiration(gomock.Any(), "token").Return(future, nil)
				s.repository.EXPECT().Confirm(gomock.Any(), "token").Return(entities.Subscriber{}, repositories.ErrNotFound)
			},
			want: wrongLink,
		},
	}

	for _, tc := range cases {
		s.Run(tc.name, func() {
			tc.prepare()

			_, err := s.service.Confirm(s.T().Context(), "token")

			s.Require().Equal(tc.want, err)
		})
	}
}

func (s *serviceSuite) TestSendDigest_StopsWhenTimeIsOver() {
	synctest.Test(s.T(), func(t *testing.T) {
		const letterTime = digestTimeout * 2 / 3

		s.repository.EXPECT().GetRecipients(gomock.Any()).Return(make([]entities.DigestRecipient, 20), nil)
		// Two rounds start in time. The second one may finish after the limit.
		s.mailer.EXPECT().Send(gomock.Any(), gomock.Any()).Times(2 * maxParallelLetters).
			DoAndReturn(func(ctx context.Context, _ mailer.Letter) error {
				time.Sleep(letterTime)

				return ctx.Err()
			})

		start := time.Now()
		delivery, err := s.service.SendDigest(t.Context(), Digest{Subject: "News", HTML: "<p>Hello</p>"})

		s.Require().NoError(err)
		s.Require().Equal(Delivery{Sent: 10, Failed: 10}, delivery)
		s.Require().Equal(2*letterTime, time.Since(start))
		s.Require().Equal(1, s.logs.FilterField(zap.Int("not_sent", 10)).Len())
	})
}

func (s *serviceSuite) TestSendDigest_CountsFailuresAndLimitsParallelLetters() {
	synctest.Test(s.T(), func(t *testing.T) {
		// arrange
		recipients := make([]entities.DigestRecipient, 20)
		for i := range recipients {
			recipients[i] = entities.DigestRecipient{ID: fmt.Sprint("id-", i), Email: fmt.Sprintf("reader-%d@example.com", i)}
		}

		var active, most atomic.Int64

		s.repository.EXPECT().GetRecipients(gomock.Any()).Return(recipients, nil)
		s.mailer.EXPECT().Send(gomock.Any(), gomock.Any()).Times(len(recipients)).
			DoAndReturn(func(ctx context.Context, letter mailer.Letter) error {
				most.Store(max(most.Load(), active.Add(1)))
				time.Sleep(time.Second)
				active.Add(-1)

				if letter.To == "reader-7@example.com" {
					return errors.New("550 reader-7@example.com is unknown")
				}

				return ctx.Err()
			})

		// act: the client leaves while the letters are on their way
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()

		delivery, err := s.service.SendDigest(ctx, Digest{Subject: "News", HTML: "<p>Hello</p>"})

		// assert
		s.Require().NoError(err)
		s.Require().Equal(Delivery{Sent: 19, Failed: 1}, delivery)
		s.Require().EqualValues(maxParallelLetters, most.Load())
		s.Require().Equal(1, s.logs.Len())
		s.Require().Equal(
			map[string]any{"subscriber_id": "id-7", "error": "550 <address> is unknown"},
			s.logs.All()[0].ContextMap(),
		)
	})
}
