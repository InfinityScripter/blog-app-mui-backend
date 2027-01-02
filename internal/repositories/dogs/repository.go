// Package dogs stores slots, clients, bookings and browser subscriptions of teacher.dog.
package dogs

import (
	"context"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

//go:generate go tool mockgen -source=repository.go -destination=mocks/repository.go -package=mocks

// Repository stores the data of the booking site.
// Methods for one row return repositories.ErrNotFound when it does not exist.
type Repository interface {
	// GetAvailableSlots returns visible slots without an active booking. to may be nil.
	GetAvailableSlots(ctx context.Context, from time.Time, to *time.Time) ([]entities.DogsSlot, error)
	GetSlots(ctx context.Context) ([]entities.DogsSlot, error)
	// CreateSlots skips periods with a start that already exists and returns only new slots.
	CreateSlots(ctx context.Context, periods []entities.DogsPeriod) ([]entities.DogsSlot, error)
	UpdateSlot(ctx context.Context, id string, isActive bool) (entities.DogsSlot, error)
	DeleteSlot(ctx context.Context, id string) error

	GetBooking(ctx context.Context, id string) (entities.DogsBooking, error)
	GetBookings(ctx context.Context) ([]entities.DogsBooking, error)
	GetClientBookings(ctx context.Context, clientID string) ([]entities.DogsBooking, error)
	// CreateBooking saves the client and the booking together. The booking joins an existing client when both the token
	// and the phone are theirs, otherwise it gets a new client. CreateBooking returns repositories.ErrNotFound when the slot
	// is hidden or in the past, and repositories.ErrDuplicate when somebody else has the slot.
	CreateBooking(ctx context.Context, booking entities.NewDogsBooking) (entities.DogsBooking, error)
	// UpdateBookingStatus returns the booking as this very change has left it: a parallel change does not show through.
	// It returns repositories.ErrNotFound when the booking does not exist or already has this status,
	// and repositories.ErrDuplicate when the slot already belongs to another booking.
	UpdateBookingStatus(ctx context.Context, id string, status entities.DogsBookingStatus) (entities.DogsBooking, error)
	// CancelBooking does the same. It returns repositories.ErrNotFound when the client has no active booking with this id.
	CancelBooking(ctx context.Context, id, clientID string) (entities.DogsBooking, error)
	DeleteBooking(ctx context.Context, id string) error
	// ClaimReminders returns confirmed bookings in the period without a reminder and marks them as reminded.
	// Parallel calls never return the same booking.
	ClaimReminders(ctx context.Context, period entities.DogsPeriod) ([]entities.DogsBooking, error)

	GetClientByToken(ctx context.Context, accessToken string) (entities.DogsClient, error)
	// GetClientByTelegramID returns the client that was linked or booked last when the account has several of them.
	GetClientByTelegramID(ctx context.Context, telegramUserID string) (entities.DogsClient, error)
	// LinkTelegram links the account to the client with this token. Other clients of the account stay linked.
	LinkTelegram(ctx context.Context, accessToken, telegramUserID string) (entities.DogsClient, error)

	// SaveSubscription replaces the owner and the keys when the browser is already known.
	SaveSubscription(ctx context.Context, clientID string, subscription entities.DogsPushSubscription) error
	GetSubscriptions(ctx context.Context, clientID string) ([]entities.DogsPushSubscription, error)
	DeleteClientSubscription(ctx context.Context, accessToken, endpoint string) error
	DeleteSubscription(ctx context.Context, endpoint string) error
}

type repository struct {
	db *postgres.DB
}

// New creates the repository.
func New(db *postgres.DB) Repository {
	return &repository{db: db}
}
