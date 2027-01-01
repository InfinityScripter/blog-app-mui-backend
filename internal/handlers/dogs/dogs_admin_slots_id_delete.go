package dogs

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbooking"
)

// DogsAdminSlotsIDDeleteHandler deletes a slot.
type DogsAdminSlotsIDDeleteHandler struct {
	bookingService dogsbooking.Service
}

// NewDogsAdminSlotsIDDeleteHandler creates the handler.
func NewDogsAdminSlotsIDDeleteHandler(bookingService dogsbooking.Service) *DogsAdminSlotsIDDeleteHandler {
	return &DogsAdminSlotsIDDeleteHandler{bookingService: bookingService}
}

// Process handles DELETE /api/dogs/admin/slots/{id}.
func (h *DogsAdminSlotsIDDeleteHandler) Process(
	ctx context.Context,
	request api.DogsAdminSlotsIdDeleteRequestObject,
) (api.DogsAdminSlotsIdDeleteResponseObject, error) {
	if err := h.bookingService.DeleteSlot(ctx, request.Id); err != nil {
		return nil, err
	}

	return api.DogsAdminSlotsIdDelete200JSONResponse{Success: true, Message: "Slot deleted"}, nil
}
