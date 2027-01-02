package dogs

import (
	"context"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/converters"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbooking"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// DogsBookingRequestsPostHandler books a slot.
type DogsBookingRequestsPostHandler struct {
	bookingService dogsbooking.Service
}

// NewDogsBookingRequestsPostHandler creates the handler.
func NewDogsBookingRequestsPostHandler(bookingService dogsbooking.Service) *DogsBookingRequestsPostHandler {
	return &DogsBookingRequestsPostHandler{bookingService: bookingService}
}

// Process handles POST /api/dogs/booking/requests.
func (h *DogsBookingRequestsPostHandler) Process(
	ctx context.Context,
	request api.DogsBookingRequestsPostRequestObject,
) (api.DogsBookingRequestsPostResponseObject, error) {
	booking, err := h.bookingService.CreateBooking(ctx, newBooking(*request.Body))
	if err != nil {
		return nil, err
	}

	return api.DogsBookingRequestsPost201JSONResponse{
		Success: true,
		Data:    api.CreatedBooking{Request: converters.DogsBooking(booking)},
	}, nil
}

// newBooking removes the spaces that people leave around their answers.
func newBooking(body api.CreateBookingRequest) entities.NewDogsBooking {
	booking := entities.NewDogsBooking{
		Name:           strings.TrimSpace(body.Name),
		Phone:          strings.TrimSpace(body.Phone),
		Dog:            strings.TrimSpace(utils.Value(body.Dog)),
		Comment:        strings.TrimSpace(utils.Value(body.Comment)),
		AccessToken:    strings.TrimSpace(utils.Value(body.AccessToken)),
		ServiceID:      strings.TrimSpace(body.ServiceId),
		SlotID:         strings.TrimSpace(body.SlotId),
		Source:         entities.DogsBookingFromSite,
		ConsentVersion: string(body.PersonalDataConsentVersion),
	}

	if body.Email != nil {
		booking.Email = new(strings.ToLower(strings.TrimSpace(*body.Email)))
	}

	if body.Source != nil {
		booking.Source = entities.DogsBookingSource(*body.Source)
	}

	return booking
}
