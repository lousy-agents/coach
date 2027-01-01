// Package store talks to the object store over HTTP.
package store

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const requestTimeout = 30 * time.Second

// Client reads buckets from one server.
type Client struct {
	base  *url.URL
	token string
	http  *http.Client
}

// New returns a client for the server at address. An empty token sends
// anonymous requests; a nil httpClient selects one with a finite timeout.
func New(address, token string, httpClient *http.Client) (*Client, error) {
	if address == "" {
		return nil, errors.New("no server address: use --server or STOCKROOM_URL")
	}
	base, err := url.Parse(address)
	if err != nil {
		return nil, fmt.Errorf("server address: %w", err)
	}
	if base.Scheme != "http" && base.Scheme != "https" || base.Host == "" {
		return nil, fmt.Errorf("server address %q: want http://host or https://host", address)
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: requestTimeout}
	}
	return &Client{base: base, token: token, http: httpClient}, nil
}

// objectsURL addresses the objects of a bucket, or one object when key is set.
func (c *Client) objectsURL(bucket, key string) *url.URL {
	u := c.base.JoinPath("b", url.PathEscape(bucket), "o")
	if key != "" {
		u = u.JoinPath(url.PathEscape(key))
	}
	return u
}

func (c *Client) get(ctx context.Context, u *url.URL) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	return c.http.Do(req)
}

// Copy writes the content of one object to w and returns its size.
func (c *Client) Copy(ctx context.Context, bucket, key string, w io.Writer) (n int64, err error) {
	resp, err := c.get(ctx, c.objectsURL(bucket, key))
	if err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, resp.Body.Close()) }()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("server answered %s", resp.Status)
	}
	n, err = io.Copy(w, resp.Body)
	if err != nil {
		return n, fmt.Errorf("read object: %w", err)
	}
	return n, nil
}
