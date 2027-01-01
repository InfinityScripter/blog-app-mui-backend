package translator

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/rest"
)

func TestRetry(t *testing.T) {
	busy := &rest.StatusError{Status: http.StatusTooManyRequests}
	broken := &rest.StatusError{Status: http.StatusBadGateway}
	refused := &rest.StatusError{Status: 456}
	offline := errors.New("connection refused")

	cases := []struct {
		name     string
		answers  []error
		want     error
		duration time.Duration
	}{
		{name: "success", answers: []error{nil}},
		{name: "success after temporary failures", answers: []error{busy, broken, nil}, duration: 2100 * time.Millisecond},
		{name: "a refusal is final", answers: []error{refused}, want: refused},
		{name: "a lost connection is final", answers: []error{offline}, want: offline},
		{name: "gives up", answers: []error{busy, busy, busy, busy, broken}, want: broken, duration: 15100 * time.Millisecond},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				start, calls := time.Now(), 0

				err := retry(t.Context(), func() error {
					calls++

					return tc.answers[calls-1]
				})

				require.Equal(t, tc.want, err)
				require.Equal(t, len(tc.answers), calls)
				require.Equal(t, tc.duration, time.Since(start))
			})
		})
	}
}

func TestRetryStopsWithContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()

		err := retry(ctx, func() error { return &rest.StatusError{Status: http.StatusTooManyRequests} })

		require.ErrorIs(t, err, context.DeadlineExceeded)
	})
}
