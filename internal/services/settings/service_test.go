package settings

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/settings/mocks"
)

const cacheTTL = 10 * time.Second

func TestService(t *testing.T) {
	suite.Run(t, new(serviceSuite))
}

type serviceSuite struct {
	suite.Suite

	repository *mocks.MockRepository
	service    Service
}

func (s *serviceSuite) SetupTest() {
	s.repository = mocks.NewMockRepository(gomock.NewController(s.T()))
	s.service = New(s.repository, map[entities.Flag]bool{entities.FlagPdCollection: true}, cacheTTL)
}

func (s *serviceSuite) TestGetFlag_FirstReadSavesDefault() {
	// arrange
	s.repository.EXPECT().GetFlag(gomock.Any(), entities.FlagPdCollection).Return(false, repositories.ErrNotFound)
	s.repository.EXPECT().SaveFlag(gomock.Any(), entities.FlagPdCollection, true).Return(nil)

	// act
	enabled, err := s.service.GetFlag(s.T().Context(), entities.FlagPdCollection)

	// assert
	s.Require().NoError(err)
	s.Require().True(enabled)
}

func (s *serviceSuite) TestGetFlag_CacheLivesTenSeconds() {
	synctest.Test(s.T(), func(t *testing.T) {
		// arrange
		s.repository.EXPECT().GetFlag(gomock.Any(), entities.FlagDogsBooking).Return(true, nil).Times(2)

		// act
		for range 3 {
			_, err := s.service.GetFlag(t.Context(), entities.FlagDogsBooking)
			s.Require().NoError(err)
		}

		time.Sleep(cacheTTL + time.Millisecond)

		enabled, err := s.service.GetFlag(t.Context(), entities.FlagDogsBooking)

		// assert
		s.Require().NoError(err)
		s.Require().True(enabled)
	})
}

func (s *serviceSuite) TestSetFlag_ClearsCache() {
	// arrange
	gomock.InOrder(
		s.repository.EXPECT().GetFlag(gomock.Any(), entities.FlagPdCollection).Return(true, nil),
		s.repository.EXPECT().SaveFlag(gomock.Any(), entities.FlagPdCollection, false).Return(nil),
		s.repository.EXPECT().GetFlag(gomock.Any(), entities.FlagPdCollection).Return(false, nil),
	)

	_, err := s.service.GetFlag(s.T().Context(), entities.FlagPdCollection)
	s.Require().NoError(err)

	// act
	s.Require().NoError(s.service.SetFlag(s.T().Context(), entities.FlagPdCollection, false))
	enabled, err := s.service.GetFlag(s.T().Context(), entities.FlagPdCollection)

	// assert
	s.Require().NoError(err)
	s.Require().False(enabled)
}
