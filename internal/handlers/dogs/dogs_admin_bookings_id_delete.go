package dogs

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbooking"
)

// DogsAdminBookingsIDDeleteHandler deletes a booking.
type DogsAdminBookingsIDDeleteHandler struct {
	bookingService dogsbooking.Service
}

// NewDogsAdminBookingsIDDeleteHandler creates the handler.
func NewDogsAdminBookingsIDDeleteHandler(bookingService dogsbooking.Service) *DogsAdminBookingsIDDeleteHandler {
	return &DogsAdminBookingsIDDeleteHandler{bookingService: bookingService}
}

// Process handles DELETE /api/dogs/admin/bookings/{id}.
func (h *DogsAdminBookingsIDDeleteHandler) Process(
	ctx context.Context,
	request api.DogsAdminBookingsIdDeleteRequestObject,
) (api.DogsAdminBookingsIdDeleteResponseObject, error) {
	if err := h.bookingService.DeleteBooking(ctx, request.Id); err != nil {
		return nil, err
	}

	return api.DogsAdminBookingsIdDelete200JSONResponse{Success: true, Message: "Booking request deleted"}, nil
}
