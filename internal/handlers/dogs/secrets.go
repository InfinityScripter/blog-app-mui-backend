// Package dogs answers requests of the booking site teacher.dog.
package dogs

import (
	"context"
	"crypto/subtle"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsbooking"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// sendReminders is the common part of both reminder operations. They are safe without a secret:
// every reminder goes out once, so an extra call has nothing to send.
func sendReminders(
	ctx context.Context,
	bookingService dogsbooking.Service,
	secret string,
	authorization *string,
) (api.RemindersResponse, error) {
	if secret != "" && !equal(utils.Value(authorization), "Bearer "+secret) {
		return api.RemindersResponse{}, apperr.Unauthorized(apperr.MessageUnauthorized)
	}

	sent, err := bookingService.SendReminders(ctx)
	if err != nil {
		return api.RemindersResponse{}, err
	}

	return api.RemindersResponse{Success: true, Data: api.RemindersResult{Reminders: api.Reminders{Due: sent, Sent: sent}}}, nil
}

// equal takes the same time for any wrong value, so the answer time does not reveal the secret.
func equal(provided, secret string) bool {
	return subtle.ConstantTimeCompare([]byte(provided), []byte(secret)) == 1
}
