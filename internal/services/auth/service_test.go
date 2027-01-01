package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	usersmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/users/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/mailer"
	mailermocks "github.com/InfinityScripter/blog-app-mui-backend/internal/services/mailer/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/workers"
)

func TestService(t *testing.T) {
	suite.Run(t, new(serviceSuite))
}

type serviceSuite struct {
	suite.Suite

	users   *usersmocks.MockRepository
	mailer  *mailermocks.MockService
	workers *workers.Pool
	service Service
}

func (s *serviceSuite) SetupTest() {
	controller := gomock.NewController(s.T())
	s.users = usersmocks.NewMockRepository(controller)
	s.mailer = mailermocks.NewMockService(controller)
	s.workers = workers.New(zap.NewNop())
	s.service = New(s.users, nil, s.mailer, s.workers, "https://site.example")
}

func (s *serviceSuite) TestSignUp_ClosedWithoutMailer() {
	s.mailer.EXPECT().IsConfigured().Return(false)

	_, _, err := s.service.SignUp(s.T().Context(), SignUpForm{Email: "a@b.com"})

	s.Require().Equal(
		apperr.Unavailable("Email service is not configured. Registration is temporarily unavailable."), err,
	)
}

// Two equal requests pass the first check together, the unique index stops the second one.
func (s *serviceSuite) TestSignUp_AddressTakenMeanwhile() {
	s.mailer.EXPECT().IsConfigured().Return(true)
	s.users.EXPECT().GetUserByEmail(gomock.Any(), "a@b.com").Return(entities.User{}, repositories.ErrNotFound)
	s.users.EXPECT().CreateUser(gomock.Any(), gomock.Any()).Return(repositories.ErrDuplicate)

	_, created, err := s.service.SignUp(s.T().Context(), SignUpForm{Email: "a@b.com", Password: "password"})

	s.Require().NoError(err)
	s.Require().False(created)
}

func (s *serviceSuite) TestSendResetCode_AnswersBeforeTheLetter() {
	// arrange
	ctx, cancel := context.WithCancel(s.T().Context())

	var code, text string

	s.users.EXPECT().GetUserByEmail(gomock.Any(), "a@b.com").Return(entities.User{ID: "user-1", Email: "a@b.com"}, nil)
	s.users.EXPECT().SetResetCode(gomock.Any(), "user-1", gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _, newCode string, _ any) error {
			code = newCode

			return nil
		})
	s.mailer.EXPECT().Send(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, letter mailer.Letter) error {
		text = letter.Text

		return errors.Join(ctx.Err(), errors.New("no connection"))
	})

	// act
	err := s.service.SendResetCode(ctx, "a@b.com")

	cancel()
	s.workers.Wait()

	// assert
	s.Require().NoError(err)
	s.Require().Contains(text, "https://site.example/auth/update-password?email=a%40b.com&code="+code)
}
