package response

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

// The address of a personal page on teacher.dog has the token of the client, and a failed deploy shows the log in public.
func TestErrorLogsRouteWithoutValues(t *testing.T) {
	// arrange
	core, logs := observer.New(zap.DebugLevel)
	responder := New(zap.New(core))
	router := chi.NewRouter()
	router.Get("/api/dogs/booking/client/{token}", func(w http.ResponseWriter, r *http.Request) {
		responder.Error(w, r, errors.New("the database is down"))
	})
	router.Post("/api/dogs/booking/client/{token}", func(w http.ResponseWriter, r *http.Request) {
		responder.BadRequest(w, r, errors.New("wrong body"))
	})

	for _, method := range []string{http.MethodGet, http.MethodPost} {
		// act
		request := httptest.NewRequestWithContext(t.Context(), method, "/api/dogs/booking/client/secret-token", nil)
		router.ServeHTTP(httptest.NewRecorder(), request)

		// assert
		entries := logs.TakeAll()
		require.Len(t, entries, 1, method)
		require.Equal(t, "/api/dogs/booking/client/{token}", entries[0].ContextMap()["route"], method)
		require.NotContains(t, entries[0].ContextMap(), "path", method)
	}
}
