package dogs

import (
	"context"
	"strings"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbooking"
)

// DogsPushUnsubscribePostHandler deletes the subscription of a browser.
type DogsPushUnsubscribePostHandler struct {
	bookingService dogsbooking.Service
}

// NewDogsPushUnsubscribePostHandler creates the handler.
func NewDogsPushUnsubscribePostHandler(bookingService dogsbooking.Service) *DogsPushUnsubscribePostHandler {
	return &DogsPushUnsubscribePostHandler{bookingService: bookingService}
}

// Process handles POST /api/dogs/push/unsubscribe.
func (h *DogsPushUnsubscribePostHandler) Process(
	ctx context.Context,
	request api.DogsPushUnsubscribePostRequestObject,
) (api.DogsPushUnsubscribePostResponseObject, error) {
	accessToken, endpoint := strings.TrimSpace(request.Body.AccessToken), strings.TrimSpace(request.Body.Endpoint)

	if err := h.bookingService.Unsubscribe(ctx, accessToken, endpoint); err != nil {
		return nil, err
	}

	return api.DogsPushUnsubscribePost200JSONResponse{Success: true, Data: api.SubscriptionResult{Success: true}}, nil
}
