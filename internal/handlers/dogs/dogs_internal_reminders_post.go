package dogs

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbooking"
)

// DogsInternalRemindersPostHandler sends the reminders that are due.
type DogsInternalRemindersPostHandler struct {
	bookingService dogsbooking.Service
	secret         string
}

// NewDogsInternalRemindersPostHandler creates the handler.
func NewDogsInternalRemindersPostHandler(bookingService dogsbooking.Service, secret string) *DogsInternalRemindersPostHandler {
	return &DogsInternalRemindersPostHandler{bookingService: bookingService, secret: secret}
}

// Process handles POST /api/dogs/internal/reminders.
func (h *DogsInternalRemindersPostHandler) Process(
	ctx context.Context,
	request api.DogsInternalRemindersPostRequestObject,
) (api.DogsInternalRemindersPostResponseObject, error) {
	response, err := sendReminders(ctx, h.bookingService, h.secret, request.Params.Authorization)
	if err != nil {
		return nil, err
	}

	return api.DogsInternalRemindersPost200JSONResponse(response), nil
}
