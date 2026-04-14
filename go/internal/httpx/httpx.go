// Package httpx provides a tiny shared HTTP client with JSON helpers and
// exponential-backoff retry on transient failures.
package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client wraps *http.Client with JSON helpers.
type Client struct {
	HTTP *http.Client
}

// NewClient returns a Client with the given overall request timeout (0 keeps
// long-lived streaming requests alive).
func NewClient(timeout time.Duration) *Client {
	return &Client{HTTP: &http.Client{Timeout: timeout}}
}

// DoJSON sends the given body as JSON, unmarshals the response into out on
// success, and returns an error with the response body on non-2xx statuses.
func (c *Client) DoJSON(ctx context.Context, method, url string, headers map[string]string, body, out any) error {
	var buf io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("httpx: marshal body: %w", err)
		}
		buf = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, buf)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &HTTPError{Status: resp.StatusCode, Body: string(data), URL: url}
	}
	if out == nil || len(data) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("httpx: unmarshal response: %w", err)
	}
	return nil
}

// HTTPError carries a non-2xx response.
type HTTPError struct {
	Status int
	Body   string
	URL    string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("http %d for %s: %s", e.Status, e.URL, e.Body)
}

// IsUnauthorized returns true for 401 responses.
func IsUnauthorized(err error) bool {
	var h *HTTPError
	if errors.As(err, &h) {
		return h.Status == http.StatusUnauthorized
	}
	return false
}
