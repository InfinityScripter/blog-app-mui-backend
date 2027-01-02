package dogsbooking

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
)

const (
	minPhoneLength   = 5
	accessTokenBytes = 32
	// remindBefore is longer than a day, so a morning lesson gets its reminder during the previous day and not at night.
	remindBefore = 30 * time.Hour
)

const (
	messageBookingNotFound = "Booking request not found"
	messageSlotReserved    = "Slot is already reserved"
)

func (s *service) GetBookings(ctx context.Context) ([]entities.DogsBooking, error) {
	return s.repository.GetBookings(ctx)
}

func (s *service) CreateBooking(ctx context.Context, booking entities.NewDogsBooking) (entities.DogsBooking, error) {
	booking.PhoneNormalized = normalizePhone(booking.Phone)
	if len(booking.PhoneNormalized) < minPhoneLength {
		return entities.DogsBooking{}, apperr.BadRequest("Invalid phone")
	}

	booking.NewAccessToken = newAccessToken()

	created, err := s.repository.CreateBooking(ctx, booking)
	if errors.Is(err, repositories.ErrDuplicate) {
		return entities.DogsBooking{}, apperr.Conflict(messageSlotReserved)
	}

	if err != nil {
		return entities.DogsBooking{}, notFound(err, messageSlotNotFound)
	}

	s.notifier.BookingCreated(ctx, created)

	return created, nil
}

func (s *service) SetBookingStatus(
	ctx context.Context,
	id string,
	status entities.DogsBookingStatus,
) (entities.DogsBooking, error) {
	booking, err := s.repository.UpdateBookingStatus(ctx, id, status)

	switch {
	case err == nil:
		s.notifier.StatusChanged(ctx, booking)

		return booking, nil
	case errors.Is(err, repositories.ErrDuplicate):
		return entities.DogsBooking{}, apperr.Conflict(messageSlotReserved)
	case errors.Is(err, repositories.ErrNotFound):
		// Nothing has changed: the booking has this status already, or there is no such booking.
		booking, err = s.repository.GetBooking(ctx, id)

		return booking, notFound(err, messageBookingNotFound)
	default:
		return entities.DogsBooking{}, err
	}
}

func (s *service) DeleteBooking(ctx context.Context, id string) error {
	return notFound(s.repository.DeleteBooking(ctx, id), messageBookingNotFound)
}

func (s *service) SendReminders(ctx context.Context) (int, error) {
	now := time.Now()

	bookings, err := s.repository.ClaimReminders(ctx, entities.DogsPeriod{StartsAt: now, EndsAt: now.Add(remindBefore)})
	if err != nil {
		return 0, err
	}

	var group sync.WaitGroup

	for _, booking := range bookings {
		group.Go(func() { s.notifier.Remind(ctx, booking) })
	}

	group.Wait()

	return len(bookings), nil
}

// normalizePhone keeps the digits and the plus in front, so a number written in two ways is the same number.
func normalizePhone(phone string) string {
	digits := strings.Map(func(symbol rune) rune {
		if symbol < '0' || symbol > '9' {
			return -1
		}

		return symbol
	}, phone)

	if strings.HasPrefix(strings.TrimSpace(phone), "+") {
		return "+" + digits
	}

	return digits
}

func newAccessToken() string {
	token := make([]byte, accessTokenBytes)
	_, _ = rand.Read(token)

	return base64.RawURLEncoding.EncodeToString(token)
}
