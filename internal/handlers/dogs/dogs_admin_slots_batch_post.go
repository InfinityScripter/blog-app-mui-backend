package dogs

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/converters"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbooking"
)

// DogsAdminSlotsBatchPostHandler adds several slots.
type DogsAdminSlotsBatchPostHandler struct {
	bookingService dogsbooking.Service
}

// NewDogsAdminSlotsBatchPostHandler creates the handler.
func NewDogsAdminSlotsBatchPostHandler(bookingService dogsbooking.Service) *DogsAdminSlotsBatchPostHandler {
	return &DogsAdminSlotsBatchPostHandler{bookingService: bookingService}
}

// Process handles POST /api/dogs/admin/slots/batch.
func (h *DogsAdminSlotsBatchPostHandler) Process(
	ctx context.Context,
	request api.DogsAdminSlotsBatchPostRequestObject,
) (api.DogsAdminSlotsBatchPostResponseObject, error) {
	periods := make([]entities.DogsPeriod, 0, len(request.Body.Slots))
	for _, period := range request.Body.Slots {
		periods = append(periods, newPeriod(period))
	}

	slots, err := h.bookingService.CreateSlots(ctx, periods)
	if err != nil {
		return nil, err
	}

	return api.DogsAdminSlotsBatchPost201JSONResponse{
		Success: true,
		Data:    api.Slots{Slots: converters.DogsSlots(slots)},
	}, nil
}
