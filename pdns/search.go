package pdns

import (
	"context"
	"net/url"
	"strconv"
)

type SearchClient struct{ client *Client }
type SearchOpts struct {
	Query      string
	Max        int
	ObjectType string
}

type SearchResult struct {
	Name, Type, ObjectType, Content, Zone, ZoneID string
	Disabled                                      bool
	TTL                                           int64
}

// List searches zones, records or comments, up to Max results.
func (c *SearchClient) List(ctx context.Context, o SearchOpts) ([]SearchResult, *Response, error) {
	if o.Query == "" || o.Max <= 0 {
		return nil, nil, errInput
	}
	q := url.Values{"q": {o.Query}, "max": {strconv.Itoa(o.Max)}}
	if o.ObjectType != "" {
		q.Set("object_type", o.ObjectType)
	}
	return fetchList(ctx, c.client, c.client.serverPath()+"/search-data"+query(q), SearchResultFromSchema)
}
