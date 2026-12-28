package pdns

import (
	"context"
	"net/url"
)

type TSIGKeyClient struct{ client *Client }
type TSIGKey struct {
	ID, Name, Type, Algorithm string
	Key                       string `json:"-"`
}

func (TSIGKey) String() string     { return "pdns.TSIGKey{redacted}" }
func (k TSIGKey) GoString() string { return k.String() }

type TSIGKeyCreateOpts struct {
	Name      string `json:"name"`
	Algorithm string `json:"algorithm"`
	Key       string `json:"key,omitempty"`
}

type TSIGKeyUpdateOpts struct {
	Name      *string `json:"name,omitempty"`
	Algorithm *string `json:"algorithm,omitempty"`
	Key       *string `json:"key,omitempty"`
}

func (c *TSIGKeyClient) path(id string) string {
	return c.client.serverPath() + "/tsigkeys/" + url.PathEscape(id)
}

func (c *TSIGKeyClient) List(ctx context.Context) ([]TSIGKey, *Response, error) {
	return fetchList(ctx, c.client, c.client.serverPath()+"/tsigkeys", TSIGKeyFromSchema)
}

func (c *TSIGKeyClient) GetByID(ctx context.Context, id string) (*TSIGKey, *Response, error) {
	if !validID(id) {
		return nil, nil, errInput
	}
	return fetchOne(ctx, c.client, "GET", c.path(id), nil, 200, TSIGKeyFromSchema)
}

func (c *TSIGKeyClient) Create(ctx context.Context, o TSIGKeyCreateOpts) (*TSIGKey, *Response, error) {
	if o.Name == "" || o.Algorithm == "" {
		return nil, nil, errInput
	}
	return fetchOne(ctx, c.client, "POST", c.client.serverPath()+"/tsigkeys", o, 201, TSIGKeyFromSchema)
}

func (c *TSIGKeyClient) Update(ctx context.Context, id string, o TSIGKeyUpdateOpts) (*TSIGKey, *Response, error) {
	if !validID(id) || o == (TSIGKeyUpdateOpts{}) {
		return nil, nil, errInput
	}
	return fetchOne(ctx, c.client, "PUT", c.path(id), o, 200, TSIGKeyFromSchema)
}

func (c *TSIGKeyClient) Delete(ctx context.Context, id string) (*Response, error) {
	if !validID(id) {
		return nil, errInput
	}
	return c.client.do(ctx, "DELETE", c.path(id), nil, nil, 204)
}
