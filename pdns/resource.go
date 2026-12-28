package pdns

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
)

type plainText string

// Some Authoritative versions wrap exported zone data and rectification results.
func (t *plainText) decode(b []byte, path string) bool {
	var value *string
	if json.Unmarshal(b, &value) != nil {
		var envelope struct{ Zone, Result *string }
		if json.Unmarshal(b, &envelope) != nil {
			return false
		}
		value = envelope.Result
		if strings.HasSuffix(path, "/export") {
			value = envelope.Zone
		}
	}
	if value == nil {
		return false
	}
	*t = plainText(*value)
	return true
}

var errInput = errors.New("invalid PowerDNS resource identifier or parameters")

func (c *Client) serverPath() string { return "/servers/" + url.PathEscape(c.server) }
func fetchOne[S, T any](ctx context.Context, c *Client, method, path string, body any, code int, convert func(S) T) (*T, *Response, error) {
	var raw *S
	r, e := c.do(ctx, method, path, body, &raw, code)
	if e != nil {
		return nil, r, e
	}
	if raw == nil {
		return nil, r, ErrInvalidResponse
	}
	x := convert(*raw)
	return &x, r, nil
}

func fetchList[S, T any](ctx context.Context, c *Client, path string, convert func(S) T) ([]T, *Response, error) {
	var raw []S
	r, e := c.do(ctx, "GET", path, nil, &raw, 200)
	if e != nil {
		return nil, r, e
	}
	if raw == nil {
		return nil, r, ErrInvalidResponse
	}
	out := make([]T, len(raw))
	for i, x := range raw {
		out[i] = convert(x)
	}
	return out, r, nil
}

// Error requests the API's diagnostic endpoint, which always returns an error.
func (c *Client) Error(ctx context.Context) (*Response, error) {
	return c.do(ctx, "GET", "/error", nil, nil, 200)
}
