// Package converters turns entities into API types when several handlers need the same conversion.
package converters

import (
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

// DogsSlot converts a slot.
func DogsSlot(slot entities.DogsSlot) api.Slot {
	return api.Slot{
		Id:        slot.ID,
		StartsAt:  timestamp.New(slot.StartsAt),
		EndsAt:    timestamp.New(slot.EndsAt),
		IsActive:  slot.IsActive,
		CreatedAt: timestamp.New(slot.CreatedAt),
		UpdatedAt: timestamp.New(slot.UpdatedAt),
	}
}

// DogsSlots converts a list of slots. The result is never nil.
func DogsSlots(slots []entities.DogsSlot) []api.Slot {
	result := make([]api.Slot, 0, len(slots))
	for _, slot := range slots {
		result = append(result, DogsSlot(slot))
	}

	return result
}

// DogsBooking converts a booking.
func DogsBooking(booking entities.DogsBooking) api.Booking {
	return api.Booking{
		Id:        booking.ID,
		ServiceId: booking.ServiceID,
		Dog:       booking.Dog,
		Comment:   booking.Comment,
		Status:    api.BookingStatus(booking.Status),
		Source:    api.BookingSource(booking.Source),
		CreatedAt: timestamp.New(booking.CreatedAt),
		UpdatedAt: timestamp.New(booking.UpdatedAt),
		Client: api.BookingClient{
			Id:          booking.ClientID,
			Name:        booking.ClientName,
			Phone:       booking.ClientPhone,
			Email:       booking.ClientEmail,
			AccessToken: booking.ClientAccessToken,
		},
		Slot: api.BookingSlot{
			Id:       booking.SlotID,
			StartsAt: timestamp.New(booking.StartsAt),
			EndsAt:   timestamp.New(booking.EndsAt),
		},
	}
}

// DogsBookings converts a list of bookings. The result is never nil.
func DogsBookings(bookings []entities.DogsBooking) []api.Booking {
	result := make([]api.Booking, 0, len(bookings))
	for _, booking := range bookings {
		result = append(result, DogsBooking(booking))
	}

	return result
}
