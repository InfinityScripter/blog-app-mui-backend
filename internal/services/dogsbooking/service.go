// Package dogsbooking has the rules of booking dog training: slots, bookings, clients and reminders.
package dogsbooking

import (
	"context"
	"errors"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	dogsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsnotifier"
)

// Service works with bookings of dog training.
type Service interface {
	// GetAvailableSlots returns slots that a visitor can book. Without from the list starts now.
	GetAvailableSlots(ctx context.Context, from, to *time.Time) ([]entities.DogsSlot, error)
	GetSlots(ctx context.Context) ([]entities.DogsSlot, error)
	// CreateSlot returns nil when a slot with this start already exists.
	CreateSlot(ctx context.Context, period entities.DogsPeriod) (*entities.DogsSlot, error)
	// CreateSlots returns only new slots: a start that already exists is skipped.
	CreateSlots(ctx context.Context, periods []entities.DogsPeriod) ([]entities.DogsSlot, error)
	SetSlotActive(ctx context.Context, id string, isActive bool) (entities.DogsSlot, error)
	DeleteSlot(ctx context.Context, id string) error

	GetBookings(ctx context.Context) ([]entities.DogsBooking, error)
	CreateBooking(ctx context.Context, booking entities.NewDogsBooking) (entities.DogsBooking, error)
	// SetBookingStatus notifies the client only when the status is really new.
	SetBookingStatus(ctx context.Context, id string, status entities.DogsBookingStatus) (entities.DogsBooking, error)
	DeleteBooking(ctx context.Context, id string) error
	// SendReminders reminds clients about confirmed lessons, once per booking, and returns the number of reminders.
	SendReminders(ctx context.Context) (int, error)

	// GetClientPortal returns the client with this token and all bookings of the client.
	GetClientPortal(ctx context.Context, accessToken string) (entities.DogsClient, []entities.DogsBooking, error)
	// CancelClientBooking cancels an active booking on behalf of the client with this token.
	CancelClientBooking(ctx context.Context, accessToken, bookingID string) (entities.DogsBooking, error)
	Subscribe(ctx context.Context, accessToken string, subscription entities.DogsPushSubscription) error
	Unsubscribe(ctx context.Context, accessToken, endpoint string) error
}

type service struct {
	repository dogsrepo.Repository
	notifier   dogsnotifier.Service
}

// New creates the service.
func New(repository dogsrepo.Repository, notifier dogsnotifier.Service) Service {
	return &service{repository: repository, notifier: notifier}
}

// notFound turns a missing row into an answer for the client.
func notFound(err error, message string) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return apperr.NotFound(message)
	}

	return err
}
