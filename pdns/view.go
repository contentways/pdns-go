package pdns

import (
	"context"
	"net/url"

	"github.com/contentways/pdns-go/pdns/schema"
)

// ViewClient manages zone membership in named views.
type ViewClient struct{ client *Client }
type View struct{ Zones []string }

func (c *ViewClient) path(name string) string {
	return c.client.serverPath() + "/views/" + url.PathEscape(name)
}

// List returns the server's view names.
func (c *ViewClient) List(ctx context.Context) ([]string, *Response, error) {
	var raw schema.Views
	r, err := c.client.do(ctx, "GET", c.client.serverPath()+"/views", nil, &raw, 200)
	if err == nil && raw.Views == nil {
		err = ErrInvalidResponse
	}
	if err != nil {
		return nil, r, err
	}
	return raw.Views, r, nil
}

// Get lists the zones associated with name.
func (c *ViewClient) Get(ctx context.Context, name string) (*View, *Response, error) {
	if !validID(name) {
		return nil, nil, errInput
	}
	return fetchOne(ctx, c.client, "GET", c.path(name), nil, 200, ViewFromSchema)
}

// AddZone adds a zone to a view. Supply the zone name, including any variant.
func (c *ViewClient) AddZone(ctx context.Context, view, name string) (*Response, error) {
	if !validID(view) || name == "" {
		return nil, errInput
	}
	return c.client.do(ctx, "POST", c.path(view), map[string]string{"name": name}, nil, 204)
}

// RemoveZone removes the association without deleting the zone.
func (c *ViewClient) RemoveZone(ctx context.Context, view, id string) (*Response, error) {
	if !validID(view) || !validID(id) {
		return nil, errInput
	}
	return c.client.do(ctx, "DELETE", c.path(view)+"/"+url.PathEscape(id), nil, nil, 204)
}
