package pdns

import (
	"context"
	"net/url"
)

type CacheClient struct{ client *Client }
type CacheFlushResult struct {
	Count  float64
	Result string
}

// Flush clears cache entries for a domain.
func (c *CacheClient) Flush(ctx context.Context, domain string) (*CacheFlushResult, *Response, error) {
	if domain == "" {
		return nil, nil, errInput
	}
	return fetchOne(ctx, c.client, "PUT", c.client.serverPath()+"/cache/flush?domain="+url.QueryEscape(domain), nil, 200, CacheFlushResultFromSchema)
}
