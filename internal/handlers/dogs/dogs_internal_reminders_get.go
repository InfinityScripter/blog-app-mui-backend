package dogs

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbooking"
)

// DogsInternalRemindersGetHandler sends the reminders that are due.
type DogsInternalRemindersGetHandler struct {
	bookingService dogsbooking.Service
	secret         string
}

// NewDogsInternalRemindersGetHandler creates the handler.
func NewDogsInternalRemindersGetHandler(bookingService dogsbooking.Service, secret string) *DogsInternalRemindersGetHandler {
	return &DogsInternalRemindersGetHandler{bookingService: bookingService, secret: secret}
}

// Process handles GET /api/dogs/internal/reminders.
func (h *DogsInternalRemindersGetHandler) Process(
	ctx context.Context,
	request api.DogsInternalRemindersGetRequestObject,
) (api.DogsInternalRemindersGetResponseObject, error) {
	response, err := sendReminders(ctx, h.bookingService, h.secret, request.Params.Authorization)
	if err != nil {
		return nil, err
	}

	return api.DogsInternalRemindersGet200JSONResponse(response), nil
}
