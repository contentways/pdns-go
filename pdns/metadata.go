package pdns

import (
	"context"
	"net/url"
)

type MetadataClient struct{ client *Client }
type Metadata struct {
	Kind     string   `json:"kind"`
	Metadata []string `json:"metadata"`
}

func (c *MetadataClient) List(ctx context.Context, zoneID string) ([]Metadata, *Response, error) {
	if !validID(zoneID) {
		return nil, nil, errZoneID
	}
	return fetchList(ctx, c.client, c.client.zonePath(zoneID)+"/metadata", MetadataFromSchema)
}

func (c *MetadataClient) path(id, kind string) string {
	return c.client.zonePath(id) + "/metadata/" + url.PathEscape(kind)
}

func (c *MetadataClient) Get(ctx context.Context, zoneID, kind string) (*Metadata, *Response, error) {
	if !validID(zoneID) || !validID(kind) {
		return nil, nil, errInput
	}
	return fetchOne(ctx, c.client, "GET", c.path(zoneID, kind), nil, 200, MetadataFromSchema)
}

func (c *MetadataClient) Create(ctx context.Context, zoneID string, m Metadata) (*Response, error) {
	if !validID(zoneID) || !validID(m.Kind) || m.Metadata == nil {
		return nil, errInput
	}
	return c.client.do(ctx, "POST", c.client.zonePath(zoneID)+"/metadata", m, nil, 204, 201)
}

func (c *MetadataClient) Update(ctx context.Context, zoneID string, m Metadata) (*Metadata, *Response, error) {
	if !validID(zoneID) || !validID(m.Kind) || m.Metadata == nil {
		return nil, nil, errInput
	}
	return fetchOne(ctx, c.client, "PUT", c.path(zoneID, m.Kind), m, 200, MetadataFromSchema)
}

func (c *MetadataClient) Delete(ctx context.Context, zoneID, kind string) (*Response, error) {
	if !validID(zoneID) || !validID(kind) {
		return nil, errInput
	}
	return c.client.do(ctx, "DELETE", c.path(zoneID, kind), nil, nil, 204)
}
