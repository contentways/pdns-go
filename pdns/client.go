// Package pdns provides a client for the PowerDNS Authoritative HTTP API.
package pdns

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

// Client shares a transport across resources. Use NewClient to construct it.
type Client struct {
	Server      ServerClient
	Cache       CacheClient
	Config      ConfigClient
	Statistics  StatisticsClient
	Search      SearchClient
	Metadata    MetadataClient
	CryptoKey   CryptoKeyClient
	TSIGKey     TSIGKeyClient
	View        ViewClient
	Network     NetworkClient
	Autoprimary AutoprimaryClient
	Zone        ZoneClient
	RRSet       RRSetClient
	config
}

// String omits credentials and endpoint details from log messages.
func (Client) String() string     { return "pdns.Client{redacted}" }
func (c Client) GoString() string { return c.String() }

type config struct {
	base, server, key string
	httpClient        http.Client
	timeout           *time.Duration
	retries           int
}

type Option func(*config)

func WithBaseURL(s string) Option { return func(c *config) { c.base = s } }
func WithAPIKey(s string) Option  { return func(c *config) { c.key = s } }

// WithServerID selects a server. An empty value keeps the default localhost.
func WithServerID(s string) Option {
	return func(c *config) {
		if s != "" {
			c.server = s
		}
	}
}

func WithHTTPClient(h *http.Client) Option {
	return func(c *config) {
		if h != nil {
			c.httpClient = *h
		}
	}
}

func WithTimeout(d time.Duration) Option { return func(c *config) { c.timeout = &d } }

// WithRetries sets the additional attempts for transient GET failures (0-5).
func WithRetries(n int) Option { return func(c *config) { c.retries = n } }

func NewClient(opts ...Option) (*Client, error) {
	c := &Client{config: config{server: "localhost", retries: 2}}
	for _, o := range opts {
		if o != nil {
			o(&c.config)
		}
	}
	if c.timeout != nil {
		c.httpClient.Timeout = *c.timeout
	}
	u, err := url.Parse(c.base)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil, errors.New("invalid PowerDNS API base URL")
	}
	if strings.TrimSpace(c.key) == "" || strings.ContainsAny(c.key, "\r\n") {
		return nil, errors.New("invalid PowerDNS API key")
	}
	if !validID(c.server) || c.retries < 0 || c.retries > 5 || c.httpClient.Timeout < 0 {
		return nil, errors.New("invalid PowerDNS client options")
	}
	if c.httpClient.Timeout == 0 {
		c.httpClient.Timeout = 30 * time.Second
	}
	c.httpClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	c.base = strings.TrimRight(u.String(), "/")
	if !strings.HasSuffix(c.base, "/api/v1") {
		c.base += "/api/v1"
	}
	c.Server.client = c
	c.Cache.client = c
	c.Config.client = c
	c.Statistics.client = c
	c.Search.client = c
	c.Metadata.client = c
	c.CryptoKey.client = c
	c.TSIGKey.client = c
	c.View.client = c
	c.Network.client = c
	c.Autoprimary.client = c
	c.Zone.client = c
	c.RRSet.client = c
	return c, nil
}

func validID(s string) bool { return strings.TrimSpace(s) != "" && s != ".." && s != "." }

type Response struct{ StatusCode, Attempts int }
type APIError struct{ StatusCode int }

func (e *APIError) Error() string { return fmt.Sprintf("PowerDNS API returned HTTP %d", e.StatusCode) }
func status(err error) int {
	var e *APIError
	if errors.As(err, &e) {
		return e.StatusCode
	}
	return 0
}

func IsNotFound(err error) bool     { return status(err) == 404 }
func IsUnauthorized(err error) bool { return status(err) == 401 || status(err) == 403 }
func IsValidation(err error) bool   { return status(err) == 400 || status(err) == 422 }

var ErrInvalidResponse = errors.New("invalid PowerDNS response")
var ErrTransport = errors.New("PowerDNS transport error")

func (c *Client) do(ctx context.Context, method, path string, body, out any, want int, other ...int) (*Response, error) {
	var data []byte
	if body != nil {
		var err error
		data, err = json.Marshal(body)
		if err != nil {
			return nil, err
		}
	}
	for attempt := 1; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, method, c.base+path, bytes.NewReader(data))
		if err != nil {
			return nil, errors.New("invalid PowerDNS request")
		}
		req.Header.Set("X-API-Key", c.key)
		req.Header.Set("Accept", "application/json")
		if _, ok := out.(*plainText); ok {
			req.Header.Set("Accept", "text/plain, application/json")
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if errors.Is(err, context.DeadlineExceeded) {
				return nil, context.DeadlineExceeded
			}
			if method != "GET" || attempt > c.retries {
				return nil, ErrTransport
			}
		} else {
			r := &Response{resp.StatusCode, attempt}
			if resp.StatusCode == want || slices.Contains(other, resp.StatusCode) {
				defer func() { _ = resp.Body.Close() }()
				if out == nil {
					return r, nil
				}
				if text, ok := out.(*plainText); ok {
					b, readErr := io.ReadAll(resp.Body)
					if readErr != nil || len(b) == 0 {
						return r, ErrInvalidResponse
					}
					if strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
						if !text.decode(b, path) {
							return r, ErrInvalidResponse
						}
					} else {
						*text = plainText(b)
					}
					return r, nil
				}
				dec := json.NewDecoder(resp.Body)
				if dec.Decode(out) != nil || dec.Decode(new(any)) != io.EOF {
					if ctx.Err() != nil {
						return r, ctx.Err()
					}
					return r, ErrInvalidResponse
				}
				return r, nil
			}
			_ = resp.Body.Close()
			transient := r.StatusCode == 502 || r.StatusCode == 503 || r.StatusCode == 504
			if method != "GET" || attempt > c.retries || !transient {
				return r, &APIError{r.StatusCode}
			}
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(100 * time.Millisecond << (attempt - 1)):
		}
	}
}

func (c *Client) zonesPath() string         { return c.serverPath() + "/zones" }
func (c *Client) zonePath(id string) string { return c.zonesPath() + "/" + url.PathEscape(id) }
