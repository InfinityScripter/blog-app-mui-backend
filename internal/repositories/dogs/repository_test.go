package dogs_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres/postgrestest"
)

const parallelCalls = 4

func addSlots(t *testing.T, repository dogs.Repository, startsIn ...time.Duration) []entities.DogsSlot {
	t.Helper()

	periods := make([]entities.DogsPeriod, 0, len(startsIn))

	for _, delay := range startsIn {
		start := time.Now().Add(delay)
		periods = append(periods, entities.DogsPeriod{StartsAt: start, EndsAt: start.Add(time.Hour)})
	}

	slots, err := repository.CreateSlots(t.Context(), periods)
	require.NoError(t, err)
	require.Len(t, slots, len(startsIn))

	return slots
}

// newBooking returns a booking of a visitor without a token. A new client gets newAccessToken.
func newBooking(slotID, phone, newAccessToken string) entities.NewDogsBooking {
	return entities.NewDogsBooking{
		Name:            "Анна",
		Phone:           phone,
		PhoneNormalized: phone,
		NewAccessToken:  newAccessToken,
		ServiceID:       "training",
		SlotID:          slotID,
		Source:          entities.DogsBookingFromSite,
		ConsentVersion:  "2026-08-01",
	}
}

func TestRefusedBookingLeavesNoClient(t *testing.T) {
	repository := dogs.New(postgrestest.New(t, postgrestest.Dogs))
	slots := addSlots(t, repository, time.Hour, -time.Hour)

	_, err := repository.CreateBooking(t.Context(), newBooking(slots[0].ID, "+71", "first"))
	require.NoError(t, err)

	_, err = repository.CreateBooking(t.Context(), newBooking(slots[0].ID, "+72", "second"))
	require.ErrorIs(t, err, repositories.ErrDuplicate)

	_, err = repository.CreateBooking(t.Context(), newBooking(slots[1].ID, "+73", "third"))
	require.ErrorIs(t, err, repositories.ErrNotFound)

	for _, token := range []string{"second", "third"} {
		_, err = repository.GetClientByToken(t.Context(), token)
		require.ErrorIs(t, err, repositories.ErrNotFound)
	}
}

func TestBookingJoinsClientWithTokenAndPhone(t *testing.T) {
	repository := dogs.New(postgrestest.New(t, postgrestest.Dogs))
	slots := addSlots(t, repository, time.Hour, 2*time.Hour, 3*time.Hour)

	first, err := repository.CreateBooking(t.Context(), newBooking(slots[0].ID, "+71", "anna"))
	require.NoError(t, err)

	next := newBooking(slots[1].ID, "+71", "unused")
	next.AccessToken, next.Name, next.Phone, next.Email = "anna", "Анна Петровна", "+7 1", new("anna@example.com")

	second, err := repository.CreateBooking(t.Context(), next)
	require.NoError(t, err)
	assert.Equal(t, first.ClientID, second.ClientID)
	assert.Equal(t, "anna", second.ClientAccessToken)
	assert.Equal(t, "Анна Петровна", second.ClientName)
	assert.Equal(t, "+7 1", second.ClientPhone)
	assert.Equal(t, new("anna@example.com"), second.ClientEmail)

	// The slot is taken, so the contacts of the client stay too.
	refused := next
	refused.Name, refused.Email = "Мария", new("maria@example.com")

	_, err = repository.CreateBooking(t.Context(), refused)
	require.ErrorIs(t, err, repositories.ErrDuplicate)

	client, err := repository.GetClientByToken(t.Context(), "anna")
	require.NoError(t, err)
	assert.Equal(t, "Анна Петровна", client.Name)
	assert.Equal(t, new("anna@example.com"), client.Email)

	// Somebody else books from the same browser.
	other := newBooking(slots[2].ID, "+72", "maria")
	other.AccessToken = "anna"

	third, err := repository.CreateBooking(t.Context(), other)
	require.NoError(t, err)
	assert.NotEqual(t, first.ClientID, third.ClientID)
	assert.Equal(t, "maria", third.ClientAccessToken)
}

func TestChangeReturnsItsOwnResult(t *testing.T) {
	repository := dogs.New(postgrestest.New(t, postgrestest.Dogs))
	slot := addSlots(t, repository, time.Hour)[0]

	booking, err := repository.CreateBooking(t.Context(), newBooking(slot.ID, "+71", "token"))
	require.NoError(t, err)

	confirmed, err := repository.UpdateBookingStatus(t.Context(), booking.ID, entities.DogsBookingConfirmed)
	require.NoError(t, err)
	assert.Equal(t, entities.DogsBookingConfirmed, confirmed.Status)
	assert.Equal(t, booking.ClientPhone, confirmed.ClientPhone)

	_, err = repository.UpdateBookingStatus(t.Context(), booking.ID, entities.DogsBookingConfirmed)
	require.ErrorIs(t, err, repositories.ErrNotFound)

	_, err = repository.CancelBooking(t.Context(), booking.ID, "another client")
	require.ErrorIs(t, err, repositories.ErrNotFound)

	cancelled, err := repository.CancelBooking(t.Context(), booking.ID, booking.ClientID)
	require.NoError(t, err)
	assert.Equal(t, entities.DogsBookingCancelled, cancelled.Status)
}

// Old data may keep the unique index from being created.
func TestCreateSlotsWithoutUniqueIndex(t *testing.T) {
	db := postgrestest.New(t, postgrestest.Dogs)
	_, err := postgres.Exec(t.Context(), db, "DROP INDEX dogs_booking_slots_starts_at_unique", nil)
	require.NoError(t, err)

	repository := dogs.New(db)
	start := time.Now().Add(time.Hour).Truncate(time.Second)
	period := entities.DogsPeriod{StartsAt: start, EndsAt: start.Add(time.Hour)}

	longer := entities.DogsPeriod{StartsAt: start, EndsAt: start.Add(2 * time.Hour)}

	slots, err := repository.CreateSlots(t.Context(), []entities.DogsPeriod{period, longer})
	require.NoError(t, err)
	require.Len(t, slots, 1)
	require.WithinDuration(t, period.EndsAt, slots[0].EndsAt, 0)

	slots, err = repository.CreateSlots(t.Context(), []entities.DogsPeriod{period})
	require.NoError(t, err)
	require.Empty(t, slots)
}

func TestParallelClaimsShareReminders(t *testing.T) {
	repository := dogs.New(postgrestest.New(t, postgrestest.Dogs))

	for _, slot := range addSlots(t, repository, time.Hour, 2*time.Hour, 3*time.Hour) {
		booking, err := repository.CreateBooking(t.Context(), newBooking(slot.ID, "+71", slot.ID))
		require.NoError(t, err)

		_, err = repository.UpdateBookingStatus(t.Context(), booking.ID, entities.DogsBookingConfirmed)
		require.NoError(t, err)
	}

	var (
		group   sync.WaitGroup
		claimed atomic.Int32
	)

	for range parallelCalls {
		group.Go(func() {
			bookings, err := repository.ClaimReminders(t.Context(), entities.DogsPeriod{
				StartsAt: time.Now(),
				EndsAt:   time.Now().Add(24 * time.Hour),
			})
			assert.NoError(t, err)
			claimed.Add(int32(len(bookings)))
		})
	}

	group.Wait()
	assert.EqualValues(t, 3, claimed.Load())
}

func TestTelegramOpensClientThatWasUsedLast(t *testing.T) {
	repository := dogs.New(postgrestest.New(t, postgrestest.Dogs))
	slots := addSlots(t, repository, time.Hour, 2*time.Hour, 3*time.Hour)

	for index, token := range []string{"laptop", "mobile"} {
		_, err := repository.CreateBooking(t.Context(), newBooking(slots[index].ID, "+71", token))
		require.NoError(t, err)
	}

	link := func(token string) error {
		_, err := repository.LinkTelegram(t.Context(), token, "501")

		return err
	}
	opened := func() string {
		client, err := repository.GetClientByTelegramID(t.Context(), "501")
		require.NoError(t, err)

		return client.AccessToken
	}

	require.NoError(t, link("mobile"))
	require.NoError(t, link("laptop"))
	assert.Equal(t, "laptop", opened())

	require.ErrorIs(t, link("missing"), repositories.ErrNotFound)
	assert.Equal(t, "laptop", opened())

	booking := newBooking(slots[2].ID, "+71", "unused")
	booking.AccessToken = "mobile"

	_, err := repository.CreateBooking(t.Context(), booking)
	require.NoError(t, err)
	assert.Equal(t, "mobile", opened())
}
