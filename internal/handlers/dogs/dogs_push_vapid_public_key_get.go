package dogs

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
)

// DogsPushVapidPublicKeyGetHandler gives the key for a subscription in the browser.
type DogsPushVapidPublicKeyGetHandler struct {
	publicKey string
}

// NewDogsPushVapidPublicKeyGetHandler creates the handler.
func NewDogsPushVapidPublicKeyGetHandler(publicKey string) *DogsPushVapidPublicKeyGetHandler {
	return &DogsPushVapidPublicKeyGetHandler{publicKey: publicKey}
}

// Process handles GET /api/dogs/push/vapid-public-key.
func (h *DogsPushVapidPublicKeyGetHandler) Process(
	_ context.Context,
	_ api.DogsPushVapidPublicKeyGetRequestObject,
) (api.DogsPushVapidPublicKeyGetResponseObject, error) {
	var publicKey *string
	if h.publicKey != "" {
		publicKey = &h.publicKey
	}

	return api.DogsPushVapidPublicKeyGet200JSONResponse{Success: true, Data: api.VapidPublicKey{PublicKey: publicKey}}, nil
}
