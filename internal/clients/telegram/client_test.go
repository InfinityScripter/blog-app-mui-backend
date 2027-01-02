package telegram_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/telegram"
)

func TestSendMessage(t *testing.T) {
	var path, body string

	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		path, body = r.URL.Path, string(data)
	}))
	defer server.Close()

	client := telegram.New(server.URL, "token")

	require.NoError(t, client.SendMessage(t.Context(), "42", "Привет"))
	assert.Equal(t, "/bottoken/sendMessage", path)
	assert.JSONEq(t, `{"chat_id": "42", "text": "Привет"}`, body)

	require.NoError(t, client.SendMessage(t.Context(), "42", "Меню",
		telegram.Button{Text: "Один", URL: "https://example.com/1"}, telegram.Button{Text: "Два", URL: "https://example.com/2"}))
	assert.JSONEq(t, `{"chat_id": "42", "text": "Меню", "reply_markup": {"inline_keyboard": [
		[{"text": "Один", "url": "https://example.com/1"}], [{"text": "Два", "url": "https://example.com/2"}]
	]}}`, body)
}

func TestErrorHidesToken(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	address := server.URL

	err := telegram.New(address, "secret-token").SendMessage(t.Context(), "42", "Привет")
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "secret-token")

	server.Close()

	err = telegram.New(address, "secret-token").SendMessage(t.Context(), "42", "Привет")
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "secret-token")
}
