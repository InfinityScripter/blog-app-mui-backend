package dogs

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/converters"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbooking"
)

// DogsAdminSlotsGetHandler lists all slots.
type DogsAdminSlotsGetHandler struct {
	bookingService dogsbooking.Service
}

// NewDogsAdminSlotsGetHandler creates the handler.
func NewDogsAdminSlotsGetHandler(bookingService dogsbooking.Service) *DogsAdminSlotsGetHandler {
	return &DogsAdminSlotsGetHandler{bookingService: bookingService}
}

// Process handles GET /api/dogs/admin/slots.
func (h *DogsAdminSlotsGetHandler) Process(
	ctx context.Context,
	_ api.DogsAdminSlotsGetRequestObject,
) (api.DogsAdminSlotsGetResponseObject, error) {
	slots, err := h.bookingService.GetSlots(ctx)
	if err != nil {
		return nil, err
	}

	return api.DogsAdminSlotsGet200JSONResponse{Success: true, Data: api.Slots{Slots: converters.DogsSlots(slots)}}, nil
}
