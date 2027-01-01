package translator

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/rest"
)

// pauses before the next attempts. Together they are long enough for a limit per second or per minute to pass.
func pauses() []time.Duration {
	return []time.Duration{600 * time.Millisecond, 1500 * time.Millisecond, 4 * time.Second, 9 * time.Second}
}

// retry repeats the request while the provider is busy or broken. Any other failure is final.
func retry(ctx context.Context, request func() error) error {
	err := request()

	for _, pause := range pauses() {
		if !isTemporary(err) {
			return err
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(pause):
		}

		err = request()
	}

	return err
}

func isTemporary(err error) bool {
	answer, ok := errors.AsType[*rest.StatusError](err)

	return ok && (answer.Status == http.StatusTooManyRequests || answer.Status >= http.StatusInternalServerError)
}
