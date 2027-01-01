package unsplash

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetRandomPhotos(t *testing.T) {
	// arrange
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/photos/random" || r.Header.Get("Authorization") != "Client-ID key" ||
			r.URL.Query().Get("query") != "cyber security" || r.URL.Query().Get("count") != "10" {
			w.WriteHeader(http.StatusBadRequest)

			return
		}

		_, _ = w.Write([]byte(`[
			{
				"urls": {"raw": "https://images.unsplash.com/photo-1?ixid=changes-every-time"},
				"links": {"download_location": "https://api.unsplash.com/photos/1/download?ixid=5"},
				"user": {"name": "Ann", "links": {"html": "https://unsplash.com/@ann"}}
			},
			{"urls": {"raw": "not an address"}},
			{"urls": {"raw": "https://images.unsplash.com/photo-2"}}
		]`))
	}))
	defer server.Close()

	// act
	photos, err := New(server.URL, "key").GetRandomPhotos(t.Context(), "cyber security")

	// assert
	require.NoError(t, err)
	require.Equal(t, []Photo{
		{
			URL:              "https://images.unsplash.com/photo-1?auto=format&fit=crop&w=1200&q=80",
			CreditName:       "Ann",
			CreditURL:        "https://unsplash.com/@ann?utm_source=aifirst&utm_medium=referral",
			DownloadLocation: new("https://api.unsplash.com/photos/1/download?ixid=5"),
		},
		{
			URL:        "https://images.unsplash.com/photo-2?auto=format&fit=crop&w=1200&q=80",
			CreditName: "Unsplash",
			CreditURL:  "https://unsplash.com?utm_source=aifirst&utm_medium=referral",
		},
	}, photos)
}

func TestReportDownloadStaysOnTheHostOfTheAPI(t *testing.T) {
	var got string

	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r.URL.String() + " " + r.Header.Get("Authorization")
	}))
	defer server.Close()

	err := New(server.URL, "key").ReportDownload(t.Context(), "https://example.com/photos/1/download?ixid=5")

	require.NoError(t, err)
	require.Equal(t, "/photos/1/download?ixid=5 Client-ID key", got)
}
