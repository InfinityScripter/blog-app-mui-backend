package workers

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestPoolRepeatsAfterFailures(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		pool := New(zap.NewNop())

		var runs atomic.Int32

		pool.Add(Job{Name: "flaky", Delay: time.Minute, Interval: time.Hour, Run: func(context.Context) error {
			if runs.Add(1) == 1 {
				panic("first run")
			}

			return errors.New("later runs")
		}})
		pool.Start(ctx)

		time.Sleep(30 * time.Second)
		synctest.Wait()
		require.Zero(t, runs.Load())

		time.Sleep(3 * time.Hour)
		synctest.Wait()
		require.EqualValues(t, 3, runs.Load())

		cancel()
		pool.Wait()
	})
}

func TestPoolDoOutlivesRequest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		pool := New(zap.NewNop())
		finished := false

		pool.Do(ctx, "letter", func(ctx context.Context) error {
			time.Sleep(time.Second)

			finished = ctx.Err() == nil

			return nil
		})
		cancel()
		pool.Wait()

		require.True(t, finished)
	})
}

func TestPoolDetach(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		service, stop := context.WithCancel(t.Context())
		pool := New(zap.NewNop())
		pool.Start(service)

		request, leave := context.WithCancel(t.Context())
		detached, cancel := pool.Detach(request)
		t.Cleanup(cancel)

		leave()
		synctest.Wait()
		require.NoError(t, detached.Err())

		stop()
		synctest.Wait()
		require.ErrorIs(t, detached.Err(), context.Canceled)
	})
}

func TestPoolHold(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		pool := New(zap.NewNop())
		release := pool.Hold()

		var finished atomic.Bool

		go func() {
			pool.Wait()
			finished.Store(true)
		}()

		synctest.Wait()
		require.False(t, finished.Load())

		release()
		synctest.Wait()
		require.True(t, finished.Load())
	})
}
