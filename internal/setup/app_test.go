package setup

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
	auditmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit/mocks"
	translationmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/services/translation/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/workers"
)

func TestShutdownAnswersReadersWhoWaitForTranslation(t *testing.T) {
	// arrange: the request ends only when translations are cancelled
	controller := gomock.NewController(t)
	translation := translationmocks.NewMockService(controller)
	audit := auditmocks.NewMockService(controller)
	cancelled := make(chan struct{})

	gomock.InOrder(
		translation.EXPECT().Cancel().Do(func() { close(cancelled) }),
		translation.EXPECT().Wait(),
	)
	audit.EXPECT().Wait()

	// The pool connects on the first query, so this test needs no database.
	db, err := postgres.New(t.Context(), "postgres://localhost/unused", 1)
	require.NoError(t, err)

	address, requested := make(chan string, 1), make(chan struct{})
	app := &App{
		config:      &config.Config{HTTPServer: config.HTTPServer{ShutdownTimeout: config.Duration(5 * time.Second)}},
		logger:      zap.NewNop(),
		blogDB:      db,
		dogsDB:      db,
		workers:     workers.New(zap.NewNop()),
		translation: translation,
		background:  []waiter{translation, audit},
		server: &http.Server{
			Addr: "127.0.0.1:0",
			BaseContext: func(listener net.Listener) context.Context {
				address <- listener.Addr().String()

				return context.Background()
			},
			Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				close(requested)

				select {
				case <-cancelled:
					w.WriteHeader(http.StatusNoContent)
				case <-r.Context().Done():
				}
			}),
		},
	}

	ctx, stop := context.WithCancel(t.Context())
	defer stop()

	finished := make(chan error, 1)

	go func() { finished <- app.Run(ctx) }()

	go func() {
		<-requested
		stop()
	}()

	// act
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+<-address, http.NoBody)
	require.NoError(t, err)

	answer, err := http.DefaultClient.Do(request)

	// assert
	require.NoError(t, err)
	require.NoError(t, answer.Body.Close())
	require.Equal(t, http.StatusNoContent, answer.StatusCode)
	require.NoError(t, <-finished)
}
