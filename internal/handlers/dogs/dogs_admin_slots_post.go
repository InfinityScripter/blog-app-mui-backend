package dogs

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/converters"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbooking"
)

// DogsAdminSlotsPostHandler adds a slot.
type DogsAdminSlotsPostHandler struct {
	bookingService dogsbooking.Service
}

// NewDogsAdminSlotsPostHandler creates the handler.
func NewDogsAdminSlotsPostHandler(bookingService dogsbooking.Service) *DogsAdminSlotsPostHandler {
	return &DogsAdminSlotsPostHandler{bookingService: bookingService}
}

// Process handles POST /api/dogs/admin/slots.
func (h *DogsAdminSlotsPostHandler) Process(
	ctx context.Context,
	request api.DogsAdminSlotsPostRequestObject,
) (api.DogsAdminSlotsPostResponseObject, error) {
	slot, err := h.bookingService.CreateSlot(ctx, newPeriod(*request.Body))
	if err != nil {
		return nil, err
	}

	var created *api.Slot
	if slot != nil {
		created = new(converters.DogsSlot(*slot))
	}

	return api.DogsAdminSlotsPost201JSONResponse{Success: true, Data: api.CreatedSlot{Slot: created}}, nil
}

func newPeriod(body api.SlotPeriod) entities.DogsPeriod {
	return entities.DogsPeriod{StartsAt: body.StartsAt.Time, EndsAt: body.EndsAt.Time}
}
