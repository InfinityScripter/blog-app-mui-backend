package dogs

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/converters"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbooking"
)

// DogsAdminBookingsIDPatchHandler changes the status of a booking.
type DogsAdminBookingsIDPatchHandler struct {
	bookingService dogsbooking.Service
}

// NewDogsAdminBookingsIDPatchHandler creates the handler.
func NewDogsAdminBookingsIDPatchHandler(bookingService dogsbooking.Service) *DogsAdminBookingsIDPatchHandler {
	return &DogsAdminBookingsIDPatchHandler{bookingService: bookingService}
}

// Process handles PATCH /api/dogs/admin/bookings/{id}.
func (h *DogsAdminBookingsIDPatchHandler) Process(
	ctx context.Context,
	request api.DogsAdminBookingsIdPatchRequestObject,
) (api.DogsAdminBookingsIdPatchResponseObject, error) {
	booking, err := h.bookingService.SetBookingStatus(ctx, request.Id, entities.DogsBookingStatus(request.Body.Status))
	if err != nil {
		return nil, err
	}

	return api.DogsAdminBookingsIdPatch200JSONResponse{
		Success: true,
		Data:    api.ChangedBooking{Booking: converters.DogsBooking(booking)},
	}, nil
}
