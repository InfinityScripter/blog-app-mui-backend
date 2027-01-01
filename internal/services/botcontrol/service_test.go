package botcontrol

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

func TestService_BotDoesNotAnswer(t *testing.T) {
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()

	dropping := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }))
	t.Cleanup(dropping.Close)

	tests := map[string]struct {
		options config.Client
		message string
		logged  string
	}{
		"closed port":        {config.Client{BaseURL: closed.URL, APIKey: "token"}, "Бот недоступен", "connection refused"},
		"dropped connection": {config.Client{BaseURL: dropping.URL, APIKey: "token"}, "Бот недоступен", "EOF"},
		"no scheme":          {config.Client{BaseURL: "127.0.0.1:8081", APIKey: "token"}, "Бот недоступен", "first path segment"},
		"broken scheme":      {config.Client{BaseURL: "http//x", APIKey: "token"}, "Бот недоступен", "unsupported protocol scheme"},
		"no address":         {config.Client{APIKey: "token"}, "Бот не настроен (BOT_CONTROL_URL)", ""},
		"no token":           {config.Client{BaseURL: closed.URL}, "Бот не настроен (BOT_CONTROL_TOKEN)", ""},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			core, logs := observer.New(zap.WarnLevel)
			service := New(test.options, zap.New(core))

			status, err := service.GetStatus(t.Context())
			require.NoError(t, err)
			require.Equal(t, entities.BotStatus{}, status)

			for _, call := range []func(ctx context.Context) error{
				func(ctx context.Context) error { _, err := service.GetProviders(ctx); return err },
				func(ctx context.Context) error { _, err := service.SetModel(ctx, "glm", "glm-5"); return err },
				func(ctx context.Context) error { _, err := service.SetMock(ctx, true); return err },
			} {
				require.Equal(t, apperr.Unavailable(test.message), call(t.Context()))
			}

			if test.logged == "" {
				require.Empty(t, logs.All())

				return
			}

			require.Len(t, logs.All(), 4, "one line per call")

			for _, entry := range logs.All() {
				require.Contains(t, entry.ContextMap()["error"], test.logged)
			}
		})
	}
}
