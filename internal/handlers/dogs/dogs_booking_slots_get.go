package dogs

import (
	"context"
	"strings"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/converters"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbooking"
)

// DogsBookingSlotsGetHandler lists free slots.
type DogsBookingSlotsGetHandler struct {
	bookingService dogsbooking.Service
}

// NewDogsBookingSlotsGetHandler creates the handler.
func NewDogsBookingSlotsGetHandler(bookingService dogsbooking.Service) *DogsBookingSlotsGetHandler {
	return &DogsBookingSlotsGetHandler{bookingService: bookingService}
}

// Process handles GET /api/dogs/booking/slots.
func (h *DogsBookingSlotsGetHandler) Process(
	ctx context.Context,
	request api.DogsBookingSlotsGetRequestObject,
) (api.DogsBookingSlotsGetResponseObject, error) {
	from, err := parseMoment("from", request.Params.From)
	if err != nil {
		return nil, err
	}

	to, err := parseMoment("to", request.Params.To)
	if err != nil {
		return nil, err
	}

	slots, err := h.bookingService.GetAvailableSlots(ctx, from, to)
	if err != nil {
		return nil, err
	}

	return api.DogsBookingSlotsGet200JSONResponse{Success: true, Data: api.Slots{Slots: converters.DogsSlots(slots)}}, nil
}

// parseMoment returns nil for an absent parameter.
func parseMoment(name string, value *string) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}

	moment, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(*value))
	if err != nil {
		return nil, apperr.BadRequest(name + ": Invalid ISO datetime")
	}

	return &moment, nil
}
