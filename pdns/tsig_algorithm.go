package pdns

import (
	"context"
	"net/url"
)

// GetByAlgorithm returns one secret using the exact key ID and algorithm.
func (c *TSIGKeyClient) GetByAlgorithm(ctx context.Context, id, algorithm string) (*TSIGKey, *Response, error) {
	if !validID(id) || !validID(algorithm) {
		return nil, nil, errInput
	}
	return fetchOne(ctx, c.client, "GET", c.path(id)+"/"+url.PathEscape(algorithm), nil, 200, TSIGKeyFromSchema)
}

// DeleteByAlgorithm never falls back to deleting by ID alone.
func (c *TSIGKeyClient) DeleteByAlgorithm(ctx context.Context, id, algorithm string) (*Response, error) {
	if !validID(id) || !validID(algorithm) {
		return nil, errInput
	}
	return c.client.do(ctx, "DELETE", c.path(id)+"/"+url.PathEscape(algorithm), nil, nil, 204)
}
