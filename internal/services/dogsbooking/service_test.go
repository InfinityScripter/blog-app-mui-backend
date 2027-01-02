package dogsbooking_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	dogsmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/dogs/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbooking"
	notifiermocks "github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsnotifier/mocks"
)

const accessToken = "token-of-anna-0123456789"

func newService(t *testing.T) (dogsbooking.Service, *dogsmocks.MockRepository, *notifiermocks.MockService) {
	t.Helper()

	controller := gomock.NewController(t)
	repository := dogsmocks.NewMockRepository(controller)
	notifier := notifiermocks.NewMockService(controller)

	return dogsbooking.New(repository, notifier), repository, notifier
}

func requireStatus(t *testing.T, err error, status int) {
	t.Helper()

	var failure *apperr.Error

	require.ErrorAs(t, err, &failure)
	assert.Equal(t, status, failure.Status)
}

func TestCreateBookingNormalizesPhone(t *testing.T) {
	for phone, want := range map[string]string{
		"+7 (900) 111-22-33": "+79001112233",
		" +79001112233":      "+79001112233",
		"8 900 111 22 33":    "89001112233",
		"12+345":             "12345",
	} {
		t.Run(phone, func(t *testing.T) {
			service, repository, notifier := newService(t)
			created := entities.DogsBooking{ID: "b-1"}

			repository.EXPECT().CreateBooking(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, booking entities.NewDogsBooking) (entities.DogsBooking, error) {
					assert.Equal(t, want, booking.PhoneNormalized)

					return created, nil
				})
			notifier.EXPECT().BookingCreated(gomock.Any(), created)

			_, err := service.CreateBooking(t.Context(), entities.NewDogsBooking{Phone: phone})

			require.NoError(t, err)
		})
	}
}

// A new client never gets the token that the visitor has sent.
func TestCreateBookingPreparesNewToken(t *testing.T) {
	service, repository, notifier := newService(t)

	repository.EXPECT().CreateBooking(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, booking entities.NewDogsBooking) (entities.DogsBooking, error) {
			assert.Equal(t, accessToken, booking.AccessToken)
			assert.Len(t, booking.NewAccessToken, 43)

			return entities.DogsBooking{}, nil
		})
	notifier.EXPECT().BookingCreated(gomock.Any(), gomock.Any())

	_, err := service.CreateBooking(t.Context(), entities.NewDogsBooking{Phone: "+79001112233", AccessToken: accessToken})

	require.NoError(t, err)
}

func TestCreateBookingFailsWithoutNotification(t *testing.T) {
	tests := map[string]struct {
		phone   string
		failure error
		status  int
	}{
		"not a phone":    {"позвоните мне", nil, http.StatusBadRequest},
		"only four":      {"12-34", nil, http.StatusBadRequest},
		"no such slot":   {"+79001112233", repositories.ErrNotFound, http.StatusNotFound},
		"slot is booked": {"+79001112233", repositories.ErrDuplicate, http.StatusConflict},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			service, repository, _ := newService(t)
			if test.failure != nil {
				repository.EXPECT().CreateBooking(gomock.Any(), gomock.Any()).Return(entities.DogsBooking{}, test.failure)
			}

			_, err := service.CreateBooking(t.Context(), entities.NewDogsBooking{Phone: test.phone})

			requireStatus(t, err, test.status)
		})
	}
}

func TestSetBookingStatusNotifiesOnlyAboutChange(t *testing.T) {
	booking := entities.DogsBooking{ID: "b-1", Status: entities.DogsBookingConfirmed}

	for _, changed := range []bool{true, false} {
		service, repository, notifier := newService(t)
		update := repository.EXPECT().UpdateBookingStatus(gomock.Any(), "b-1", booking.Status)

		if changed {
			// The notification is about the change itself: the booking is not read again, it may be cancelled by now.
			update.Return(booking, nil)
			notifier.EXPECT().StatusChanged(gomock.Any(), booking)
		} else {
			update.Return(entities.DogsBooking{}, repositories.ErrNotFound)
			repository.EXPECT().GetBooking(gomock.Any(), "b-1").Return(booking, nil)
		}

		got, err := service.SetBookingStatus(t.Context(), "b-1", booking.Status)

		require.NoError(t, err)
		assert.Equal(t, booking, got)
	}
}

func TestCancelHidesForeignBooking(t *testing.T) {
	service, repository, _ := newService(t)
	repository.EXPECT().GetClientByToken(gomock.Any(), accessToken).Return(entities.DogsClient{ID: "anna"}, nil)
	repository.EXPECT().CancelBooking(gomock.Any(), "b-1", "anna").Return(entities.DogsBooking{}, repositories.ErrNotFound)
	repository.EXPECT().GetBooking(gomock.Any(), "b-1").Return(entities.DogsBooking{ID: "b-1", ClientID: "petr"}, nil)

	_, err := service.CancelClientBooking(t.Context(), accessToken, "b-1")

	requireStatus(t, err, http.StatusNotFound)
}

func TestSendReminders(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		service, repository, notifier := newService(t)
		window := entities.DogsPeriod{StartsAt: time.Now(), EndsAt: time.Now().Add(30 * time.Hour)}
		bookings := []entities.DogsBooking{{ID: "b-1"}, {ID: "b-2"}}

		repository.EXPECT().ClaimReminders(gomock.Any(), window).Return(bookings, nil)
		notifier.EXPECT().Remind(gomock.Any(), bookings[0])
		notifier.EXPECT().Remind(gomock.Any(), bookings[1])

		sent, err := service.SendReminders(t.Context())

		require.NoError(t, err)
		assert.Equal(t, 2, sent)
	})
}

func TestDatabaseFailureIsNotAnAnswer(t *testing.T) {
	service, repository, _ := newService(t)
	broken := errors.New("no connection")

	repository.EXPECT().GetClientByToken(gomock.Any(), accessToken).Return(entities.DogsClient{}, broken)

	_, _, err := service.GetClientPortal(t.Context(), accessToken)

	require.ErrorIs(t, err, broken)
}
