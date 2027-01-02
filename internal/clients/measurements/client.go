// Package measurements reads public measurements of language models. The source has no API: its data is in the script of the page.
package measurements

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/rest"
)

const (
	timeout = 20 * time.Second
	// maxScriptBytes is far above the real size. The syntax tree takes much more memory than the text.
	maxScriptBytes = 4_000_000
)

// The script must be on the same site, so the address starts with a slash.
var scriptPattern = regexp.MustCompile(`(?i)<script\b[^>]*\ssrc=["'](/assets/index-[\w-]+\.js)["']`)

//go:generate go tool mockgen -source=client.go -destination=mocks/client.go -package=mocks

// Client reads the current measurements.
type Client interface {
	Get(ctx context.Context) (Bundle, error)
}

type client struct {
	http *rest.Client
}

// New creates the client.
func New(baseURL string) Client {
	return &client{http: rest.New("measurements", baseURL, timeout).WithoutRedirects()}
}

func (c *client) Get(ctx context.Context) (Bundle, error) {
	page, err := c.http.Do(ctx, rest.Request{
		Path:  "/",
		Query: url.Values{"chart": {"tokens-task"}, "scatter": {"tokens-task"}},
	})
	if err != nil {
		return Bundle{}, err
	}

	address := scriptPattern.FindSubmatch(page.Body)
	if address == nil {
		return Bundle{}, errors.New("measurements: the page has no script")
	}

	script, err := c.http.Do(ctx, rest.Request{Path: string(address[1])})
	if err != nil {
		return Bundle{}, err
	}

	if len(script.Body) > maxScriptBytes {
		return Bundle{}, errors.New("measurements: the script is too large")
	}

	bundle, err := parseBundle(script.Body)
	if err != nil {
		return Bundle{}, fmt.Errorf("measurements: %w", err)
	}

	return bundle, nil
}
