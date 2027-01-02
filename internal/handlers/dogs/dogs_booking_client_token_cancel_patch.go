package dogs

import (
	"context"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/converters"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbooking"
)

// DogsBookingClientTokenCancelPatchHandler cancels a booking for its client.
type DogsBookingClientTokenCancelPatchHandler struct {
	bookingService dogsbooking.Service
}

// NewDogsBookingClientTokenCancelPatchHandler creates the handler.
func NewDogsBookingClientTokenCancelPatchHandler(bookingService dogsbooking.Service) *DogsBookingClientTokenCancelPatchHandler {
	return &DogsBookingClientTokenCancelPatchHandler{bookingService: bookingService}
}

// Process handles PATCH /api/dogs/booking/client/{token}/cancel.
func (h *DogsBookingClientTokenCancelPatchHandler) Process(
	ctx context.Context,
	request api.DogsBookingClientTokenCancelPatchRequestObject,
) (api.DogsBookingClientTokenCancelPatchResponseObject, error) {
	booking, err := h.bookingService.CancelClientBooking(ctx, request.Token, strings.TrimSpace(request.Body.RequestId))
	if err != nil {
		return nil, err
	}

	return api.DogsBookingClientTokenCancelPatch200JSONResponse{
		Success: true,
		Data:    api.ChangedBooking{Booking: converters.DogsBooking(booking)},
	}, nil
}
