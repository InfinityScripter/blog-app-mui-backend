package rest

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDoJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)

		if r.Method != http.MethodPost || r.URL.Path != "/v1/echo" || r.URL.Query().Get("page") != "2" ||
			r.Header.Get("X-Api-Key") != "key" || r.Header.Get("Content-Type") != "application/json" || string(body) != `{"a":1}` {
			w.WriteHeader(http.StatusTeapot)

			return
		}

		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(server.Close)

	result, err := DoJSON[map[string]bool](t.Context(), New("echo", server.URL+"/v1/", time.Second), Request{
		Method: http.MethodPost,
		Path:   "/echo",
		Query:  url.Values{"page": {"2"}},
		Header: http.Header{"x-api-key": {"key"}},
		JSON:   map[string]int{"a": 1},
	})

	require.NoError(t, err)
	require.Equal(t, map[string]bool{"ok": true}, result)
}

func TestDoKeepsSecretsOutOfErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte("person@example.com"))
	}))

	client := New("telegram", server.URL, time.Second)

	response, err := client.Do(t.Context(), Request{Path: "/bot123:secret/send"})

	var status *StatusError

	require.ErrorAs(t, err, &status)
	require.Equal(t, http.StatusForbidden, status.Status)
	require.Equal(t, "person@example.com", string(response.Body))
	require.NotContains(t, err.Error(), "person@example.com")

	server.Close()

	_, err = client.Do(t.Context(), Request{Path: "/bot123:secret/send"})
	require.Error(t, err)
	require.NotContains(t, err.Error(), "secret")

	_, err = New("telegram", "127.0.0.1:80", time.Second).Do(t.Context(), Request{Path: "/bot123:secret/send"})
	require.ErrorContains(t, err, "build request")
	require.NotContains(t, err.Error(), "secret")
}

func TestDoWithoutRedirects(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/old" {
			http.Redirect(w, r, "/new", http.StatusFound)
		}
	}))
	t.Cleanup(server.Close)

	_, err := New("pages", server.URL, time.Second).Do(t.Context(), Request{Path: "/old"})
	require.NoError(t, err)

	response, err := New("pages", server.URL, time.Second).WithoutRedirects().Do(t.Context(), Request{Path: "/old"})
	require.Error(t, err)
	require.Equal(t, http.StatusFound, response.Status)
}
