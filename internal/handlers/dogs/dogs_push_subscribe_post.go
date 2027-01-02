package dogs

import (
	"context"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbooking"
)

// DogsPushSubscribePostHandler saves the subscription of a browser.
type DogsPushSubscribePostHandler struct {
	bookingService dogsbooking.Service
}

// NewDogsPushSubscribePostHandler creates the handler.
func NewDogsPushSubscribePostHandler(bookingService dogsbooking.Service) *DogsPushSubscribePostHandler {
	return &DogsPushSubscribePostHandler{bookingService: bookingService}
}

// Process handles POST /api/dogs/push/subscribe.
func (h *DogsPushSubscribePostHandler) Process(
	ctx context.Context,
	request api.DogsPushSubscribePostRequestObject,
) (api.DogsPushSubscribePostResponseObject, error) {
	subscription := request.Body.Subscription

	err := h.bookingService.Subscribe(ctx, request.Body.AccessToken, entities.DogsPushSubscription{
		Endpoint: strings.TrimSpace(subscription.Endpoint),
		P256dh:   strings.TrimSpace(subscription.Keys.P256dh),
		Auth:     strings.TrimSpace(subscription.Keys.Auth),
	})
	if err != nil {
		return nil, err
	}

	return api.DogsPushSubscribePost200JSONResponse{Success: true, Data: api.SubscriptionResult{Success: true}}, nil
}
