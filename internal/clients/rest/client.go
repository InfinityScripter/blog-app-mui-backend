// Package rest is a small HTTP client for remote services.
package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// maxResponseBytes protects the memory from an endless answer.
const maxResponseBytes = 16 << 20

// Client calls one remote service.
type Client struct {
	name    string
	baseURL string
	http    *http.Client
}

// Request describes one call. Use either JSON or Form.
type Request struct {
	Method string
	Path   string
	Query  url.Values
	Header http.Header
	JSON   any
	Form   url.Values
}

// Response is the whole answer.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

// StatusError means that the service answered, but not with 2xx.
type StatusError struct {
	Service string
	Status  int
	Body    []byte
}

// Error implements error. The body stays out of it: it may hold personal data.
func (e *StatusError) Error() string {
	return fmt.Sprintf("%s answered with status %d", e.Service, e.Status)
}

// New creates a client. name goes to error texts. timeout limits one call together with reading the answer.
func New(name, baseURL string, timeout time.Duration) *Client {
	return &Client{
		name:    name,
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: timeout},
	}
}

// WithoutRedirects makes a redirect a failed answer. Use it when the key or the trust belongs to one address only.
func (c *Client) WithoutRedirects() *Client {
	c.http.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	return c
}

// Do sends the request and reads the answer. An answer outside 2xx is a *StatusError together with the response.
func (c *Client) Do(ctx context.Context, request Request) (*Response, error) {
	built, err := c.build(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("%s: build request: %w", c.name, withoutURL(err))
	}

	answer, err := c.http.Do(built)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", c.name, withoutURL(err))
	}

	defer func() { _ = answer.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(answer.Body, maxResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("%s: read answer: %w", c.name, err)
	}

	if len(body) > maxResponseBytes {
		return nil, fmt.Errorf("%s: the answer is too large", c.name)
	}

	response := &Response{Status: answer.StatusCode, Header: answer.Header, Body: body}

	if answer.StatusCode < http.StatusOK || answer.StatusCode >= http.StatusMultipleChoices {
		return response, &StatusError{Service: c.name, Status: answer.StatusCode, Body: body}
	}

	return response, nil
}

// DoJSON sends the request and decodes the answer.
func DoJSON[T any](ctx context.Context, client *Client, request Request) (T, error) {
	var result T

	response, err := client.Do(ctx, request)
	if err != nil {
		return result, err
	}

	if err = json.Unmarshal(response.Body, &result); err != nil {
		return result, fmt.Errorf("%s: decode answer: %w", client.name, err)
	}

	return result, nil
}

func (c *Client) build(ctx context.Context, request Request) (*http.Request, error) {
	var (
		body        io.Reader
		contentType string
	)

	switch {
	case request.JSON != nil:
		data, err := json.Marshal(request.JSON)
		if err != nil {
			return nil, err
		}

		body, contentType = bytes.NewReader(data), "application/json"
	case request.Form != nil:
		body, contentType = strings.NewReader(request.Form.Encode()), "application/x-www-form-urlencoded"
	}

	address := c.baseURL + request.Path
	if len(request.Query) > 0 {
		address += "?" + request.Query.Encode()
	}

	method := request.Method
	if method == "" {
		method = http.MethodGet
	}

	built, err := http.NewRequestWithContext(ctx, method, address, body)
	if err != nil {
		return nil, err
	}

	for name, values := range request.Header {
		built.Header[http.CanonicalHeaderKey(name)] = values
	}

	if contentType != "" {
		built.Header.Set("Content-Type", contentType)
	}

	return built, nil
}

// withoutURL removes the address from the error: some services have a token in it.
func withoutURL(err error) error {
	if urlError, ok := errors.AsType[*url.Error](err); ok {
		return urlError.Err
	}

	return err
}
