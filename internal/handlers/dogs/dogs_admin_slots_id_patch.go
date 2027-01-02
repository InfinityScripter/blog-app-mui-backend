package dogs

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/converters"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbooking"
)

// DogsAdminSlotsIDPatchHandler shows or hides a slot.
type DogsAdminSlotsIDPatchHandler struct {
	bookingService dogsbooking.Service
}

// NewDogsAdminSlotsIDPatchHandler creates the handler.
func NewDogsAdminSlotsIDPatchHandler(bookingService dogsbooking.Service) *DogsAdminSlotsIDPatchHandler {
	return &DogsAdminSlotsIDPatchHandler{bookingService: bookingService}
}

// Process handles PATCH /api/dogs/admin/slots/{id}.
func (h *DogsAdminSlotsIDPatchHandler) Process(
	ctx context.Context,
	request api.DogsAdminSlotsIdPatchRequestObject,
) (api.DogsAdminSlotsIdPatchResponseObject, error) {
	slot, err := h.bookingService.SetSlotActive(ctx, request.Id, request.Body.IsActive)
	if err != nil {
		return nil, err
	}

	return api.DogsAdminSlotsIdPatch200JSONResponse{Success: true, Data: api.ChangedSlot{Slot: converters.DogsSlot(slot)}}, nil
}
