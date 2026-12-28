package pdns

import (
	"context"
	"net/netip"

	"github.com/contentways/pdns-go/pdns/schema"
)

type NetworkClient struct{ client *Client }
type Network struct{ Network, View string }

// List returns network prefixes and their assigned views.
func (c *NetworkClient) List(ctx context.Context) ([]Network, *Response, error) {
	var raw schema.Networks
	r, err := c.client.do(ctx, "GET", c.client.serverPath()+"/networks", nil, &raw, 200)
	if err != nil {
		return nil, r, err
	}
	if raw.Networks == nil {
		return nil, r, ErrInvalidResponse
	}
	out := make([]Network, len(raw.Networks))
	for i, x := range raw.Networks {
		out[i] = NetworkFromSchema(x)
	}
	return out, r, nil
}
func (c *NetworkClient) path(prefix netip.Prefix) string {
	return c.client.serverPath() + "/networks/" + prefix.Masked().String()
}

// Get returns the mapping for an IPv4 or IPv6 prefix.
func (c *NetworkClient) Get(ctx context.Context, prefix netip.Prefix) (*Network, *Response, error) {
	if !prefix.IsValid() {
		return nil, nil, errInput
	}
	return fetchOne(ctx, c.client, "GET", c.path(prefix), nil, 200, NetworkFromSchema)
}

// SetView assigns a network to a view. Use ClearView for removal.
func (c *NetworkClient) SetView(ctx context.Context, prefix netip.Prefix, view string) (*Response, error) {
	if !validID(view) {
		return nil, errInput
	}
	return c.set(ctx, prefix, view)
}

// ClearView removes the mapping using an empty view name.
func (c *NetworkClient) ClearView(ctx context.Context, prefix netip.Prefix) (*Response, error) {
	return c.set(ctx, prefix, "")
}
func (c *NetworkClient) set(ctx context.Context, prefix netip.Prefix, view string) (*Response, error) {
	if !prefix.IsValid() || prefix != prefix.Masked() {
		return nil, errInput
	}
	return c.client.do(ctx, "PUT", c.path(prefix), map[string]string{"view": view}, nil, 204)
}
