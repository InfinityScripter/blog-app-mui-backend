package dogs

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/converters"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbooking"
)

// DogsAdminBookingsGetHandler lists all bookings.
type DogsAdminBookingsGetHandler struct {
	bookingService dogsbooking.Service
}

// NewDogsAdminBookingsGetHandler creates the handler.
func NewDogsAdminBookingsGetHandler(bookingService dogsbooking.Service) *DogsAdminBookingsGetHandler {
	return &DogsAdminBookingsGetHandler{bookingService: bookingService}
}

// Process handles GET /api/dogs/admin/bookings.
func (h *DogsAdminBookingsGetHandler) Process(
	ctx context.Context,
	_ api.DogsAdminBookingsGetRequestObject,
) (api.DogsAdminBookingsGetResponseObject, error) {
	bookings, err := h.bookingService.GetBookings(ctx)
	if err != nil {
		return nil, err
	}

	return api.DogsAdminBookingsGet200JSONResponse{
		Success: true,
		Data:    api.Bookings{Bookings: converters.DogsBookings(bookings)},
	}, nil
}
