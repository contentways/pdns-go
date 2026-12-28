package pdns

import (
	"context"
	"net/url"
)

type ConfigClient struct{ client *Client }
type ConfigSetting struct{ Name, Type, Value string }

func (c *ConfigClient) List(ctx context.Context) ([]ConfigSetting, *Response, error) {
	return fetchList(ctx, c.client, c.client.serverPath()+"/config", ConfigSettingFromSchema)
}

// Get queries the legacy individual setting endpoint.
//
// Deprecated: use Lookup. The individual endpoint was removed in schema 0.0.24.
func (c *ConfigClient) Get(ctx context.Context, name string) (*ConfigSetting, *Response, error) {
	if !validID(name) {
		return nil, nil, errInput
	}
	return fetchOne(ctx, c.client, "GET", c.client.serverPath()+"/config/"+url.PathEscape(name), nil, 200, ConfigSettingFromSchema)
}

// Lookup reads the full settings inventory and finds one entry locally.
// An absent setting returns nil with the original HTTP response and no error.
func (c *ConfigClient) Lookup(ctx context.Context, name string) (*ConfigSetting, *Response, error) {
	if !validID(name) {
		return nil, nil, errInput
	}
	items, r, err := c.List(ctx)
	if err != nil {
		return nil, r, err
	}
	for i := range items {
		if items[i].Name == name {
			return &items[i], r, nil
		}
	}
	return nil, r, nil
}
