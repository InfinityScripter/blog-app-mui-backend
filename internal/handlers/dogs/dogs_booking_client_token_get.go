package dogs

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/converters"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbooking"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

// DogsBookingClientTokenGetHandler shows the personal page of a client.
type DogsBookingClientTokenGetHandler struct {
	bookingService dogsbooking.Service
}

// NewDogsBookingClientTokenGetHandler creates the handler.
func NewDogsBookingClientTokenGetHandler(bookingService dogsbooking.Service) *DogsBookingClientTokenGetHandler {
	return &DogsBookingClientTokenGetHandler{bookingService: bookingService}
}

// Process handles GET /api/dogs/booking/client/{token}.
func (h *DogsBookingClientTokenGetHandler) Process(
	ctx context.Context,
	request api.DogsBookingClientTokenGetRequestObject,
) (api.DogsBookingClientTokenGetResponseObject, error) {
	client, bookings, err := h.bookingService.GetClientPortal(ctx, request.Token)
	if err != nil {
		return nil, err
	}

	return api.DogsBookingClientTokenGet200JSONResponse{
		Success: true,
		Data: api.ClientPortal{
			Client: api.Client{
				Id:             client.ID,
				Name:           client.Name,
				Phone:          client.Phone,
				Email:          client.Email,
				AccessToken:    client.AccessToken,
				TelegramUserId: client.TelegramUserID,
				CreatedAt:      timestamp.New(client.CreatedAt),
				UpdatedAt:      timestamp.New(client.UpdatedAt),
			},
			Requests: converters.DogsBookings(bookings),
		},
	}, nil
}
