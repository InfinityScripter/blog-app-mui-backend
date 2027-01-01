// Package unsplash gets photos for posts from the Unsplash API.
package unsplash

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/rest"
)

const (
	timeout = 10 * time.Second
	// photosPerRequest keeps the number of requests low: the free plan allows 50 per hour.
	photosPerRequest = 10
	// photoFormat makes every address look the same. The query of the original address changes with each request,
	// so with it the same photo would look like a new one.
	photoFormat = "auto=format&fit=crop&w=1200&q=80"
	// referral is required in every link to unsplash.com.
	referral       = "utm_source=aifirst&utm_medium=referral"
	homePage       = "https://unsplash.com"
	unknownCreator = "Unsplash"
)

//go:generate go tool mockgen -source=client.go -destination=mocks/client.go -package=mocks

// Client calls the Unsplash API.
type Client interface {
	// GetRandomPhotos returns wide photos for an English search text.
	GetRandomPhotos(ctx context.Context, search string) ([]Photo, error)
	// ReportDownload tells that a photo got on a page. The terms of the API require it.
	ReportDownload(ctx context.Context, location string) error
}

// Photo is a picture with the name and the link that must be shown next to it.
type Photo struct {
	URL              string
	CreditName       string
	CreditURL        string
	DownloadLocation *string
}

type randomPhoto struct {
	URLs struct {
		Raw string `json:"raw"`
	} `json:"urls"`
	Links struct {
		DownloadLocation *string `json:"download_location"`
	} `json:"links"`
	User struct {
		Name  string `json:"name"`
		Links struct {
			HTML string `json:"html"`
		} `json:"links"`
	} `json:"user"`
}

type client struct {
	rest *rest.Client
	key  string
}

// New creates the client.
func New(baseURL, key string) Client {
	return &client{rest: rest.New("unsplash", baseURL, timeout), key: key}
}

func (c *client) GetRandomPhotos(ctx context.Context, search string) ([]Photo, error) {
	found, err := rest.DoJSON[[]randomPhoto](ctx, c.rest, rest.Request{
		Path: "/photos/random",
		Query: url.Values{
			"query":          {search},
			"orientation":    {"landscape"},
			"content_filter": {"high"},
			"count":          {strconv.Itoa(photosPerRequest)},
		},
		Header: c.header(),
	})
	if err != nil {
		return nil, err
	}

	photos := make([]Photo, 0, len(found))

	for _, item := range found {
		if photo, ok := item.convert(); ok {
			photos = append(photos, photo)
		}
	}

	return photos, nil
}

// ReportDownload keeps only the path and the query of the location, so the key never goes to another host.
func (c *client) ReportDownload(ctx context.Context, location string) error {
	address, err := url.Parse(location)
	if err != nil {
		return fmt.Errorf("unsplash: parse download location: %w", err)
	}

	_, err = c.rest.Do(ctx, rest.Request{Path: address.EscapedPath(), Query: address.Query(), Header: c.header()})

	return err
}

func (c *client) header() http.Header {
	return http.Header{"Authorization": {"Client-ID " + c.key}, "Accept-Version": {"v1"}}
}

func (p randomPhoto) convert() (Photo, bool) {
	address, err := url.Parse(p.URLs.Raw)
	if err != nil || address.Host == "" {
		return Photo{}, false
	}

	address.RawQuery = photoFormat
	address.Fragment = ""

	photo := Photo{
		URL:              address.String(),
		CreditName:       p.User.Name,
		CreditURL:        p.User.Links.HTML,
		DownloadLocation: p.Links.DownloadLocation,
	}

	if photo.CreditName == "" {
		photo.CreditName = unknownCreator
	}

	if photo.CreditURL == "" {
		photo.CreditURL = homePage
	}

	photo.CreditURL += "?" + referral

	return photo, true
}
