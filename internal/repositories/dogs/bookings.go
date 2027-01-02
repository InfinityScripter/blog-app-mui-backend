package dogs

import (
	"context"
	_ "embed"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

var (
	//go:embed queries/get_booking.sql
	getBookingQuery string
	//go:embed queries/get_bookings.sql
	getBookingsQuery string
	//go:embed queries/get_client_bookings.sql
	getClientBookingsQuery string
	//go:embed queries/update_client.sql
	updateClientQuery string
	//go:embed queries/create_client.sql
	createClientQuery string
	//go:embed queries/create_booking.sql
	createBookingQuery string
	//go:embed queries/update_booking_status.sql
	updateBookingStatusQuery string
	//go:embed queries/cancel_booking.sql
	cancelBookingQuery string
	//go:embed queries/delete_booking.sql
	deleteBookingQuery string
	//go:embed queries/claim_reminders.sql
	claimRemindersQuery string
)

func (r *repository) GetBooking(ctx context.Context, id string) (entities.DogsBooking, error) {
	booking, err := postgres.Get[entities.DogsBooking](ctx, r.db, getBookingQuery, pgx.NamedArgs{"id": id})
	if err != nil {
		return entities.DogsBooking{}, fmt.Errorf("dogs repository: get booking: %w", err)
	}

	return booking, nil
}

func (r *repository) GetBookings(ctx context.Context) ([]entities.DogsBooking, error) {
	bookings, err := postgres.Select[entities.DogsBooking](ctx, r.db, getBookingsQuery, nil)
	if err != nil {
		return nil, fmt.Errorf("dogs repository: get bookings: %w", err)
	}

	return bookings, nil
}

func (r *repository) GetClientBookings(ctx context.Context, clientID string) ([]entities.DogsBooking, error) {
	bookings, err := postgres.Select[entities.DogsBooking](ctx, r.db, getClientBookingsQuery, pgx.NamedArgs{"client_id": clientID})
	if err != nil {
		return nil, fmt.Errorf("dogs repository: get client bookings: %w", err)
	}

	return bookings, nil
}

func (r *repository) CreateBooking(ctx context.Context, booking entities.NewDogsBooking) (entities.DogsBooking, error) {
	var created entities.DogsBooking

	err := r.db.DoInTransaction(ctx, func(ctx context.Context) error {
		clientID, err := r.saveClient(ctx, booking)
		if err != nil {
			return err
		}

		id := uuid.NewString()

		// The query takes only a visible future slot, and the unique index lets one active booking in.
		inserted, err := postgres.Exec(ctx, r.db, createBookingQuery, pgx.NamedArgs{
			"id":              id,
			"client_id":       clientID,
			"slot_id":         booking.SlotID,
			"service_id":      booking.ServiceID,
			"dog":             booking.Dog,
			"comment":         booking.Comment,
			"source":          booking.Source,
			"consent_version": booking.ConsentVersion,
		})
		if err != nil {
			return err
		}

		if inserted == 0 {
			return repositories.ErrNotFound
		}

		created, err = postgres.Get[entities.DogsBooking](ctx, r.db, getBookingQuery, pgx.NamedArgs{"id": id})

		return err
	})
	if err != nil {
		return entities.DogsBooking{}, fmt.Errorf("dogs repository: create booking: %w", err)
	}

	return created, nil
}

// saveClient updates the client with this token and this phone, or adds a new one, and returns the id.
func (r *repository) saveClient(ctx context.Context, booking entities.NewDogsBooking) (string, error) {
	args := pgx.NamedArgs{
		"id":               uuid.NewString(),
		"name":             booking.Name,
		"phone":            booking.Phone,
		"phone_normalized": booking.PhoneNormalized,
		"email":            booking.Email,
		"access_token":     booking.AccessToken,
		"new_access_token": booking.NewAccessToken,
	}

	id, err := postgres.Value[string](ctx, r.db, updateClientQuery, args)
	if errors.Is(err, repositories.ErrNotFound) {
		return postgres.Value[string](ctx, r.db, createClientQuery, args)
	}

	return id, err
}

func (r *repository) UpdateBookingStatus(
	ctx context.Context,
	id string,
	status entities.DogsBookingStatus,
) (entities.DogsBooking, error) {
	booking, err := postgres.Get[entities.DogsBooking](ctx, r.db, updateBookingStatusQuery, pgx.NamedArgs{"id": id, "status": status})
	if err != nil {
		return entities.DogsBooking{}, fmt.Errorf("dogs repository: update booking status: %w", err)
	}

	return booking, nil
}

func (r *repository) CancelBooking(ctx context.Context, id, clientID string) (entities.DogsBooking, error) {
	booking, err := postgres.Get[entities.DogsBooking](ctx, r.db, cancelBookingQuery, pgx.NamedArgs{"id": id, "client_id": clientID})
	if err != nil {
		return entities.DogsBooking{}, fmt.Errorf("dogs repository: cancel booking: %w", err)
	}

	return booking, nil
}

func (r *repository) DeleteBooking(ctx context.Context, id string) error {
	return r.deleteOne(ctx, "delete booking", deleteBookingQuery, id)
}

func (r *repository) ClaimReminders(ctx context.Context, period entities.DogsPeriod) ([]entities.DogsBooking, error) {
	bookings, err := postgres.Select[entities.DogsBooking](
		ctx,
		r.db,
		claimRemindersQuery,
		pgx.NamedArgs{"from": period.StartsAt, "to": period.EndsAt},
	)
	if err != nil {
		return nil, fmt.Errorf("dogs repository: claim reminders: %w", err)
	}

	return bookings, nil
}
