package pdns

import (
	"context"
	"encoding/json"
	"net/netip"
	"net/url"

	"github.com/contentways/pdns-go/pdns/schema"
)

type AutoprimaryClient struct{ client *Client }
type Autoprimary struct {
	IP         string `json:"ip"`
	Nameserver string `json:"nameserver"`
	Account    string `json:"account"`
}

func (c *AutoprimaryClient) List(ctx context.Context) ([]Autoprimary, *Response, error) {
	var body json.RawMessage
	r, err := c.client.do(ctx, "GET", c.client.serverPath()+"/autoprimaries", nil, &body, 200)
	if err != nil {
		return nil, r, err
	}
	// Swagger describes one object, but Authoritative 4.9 returns an array.
	var rows []schema.Autoprimary
	if len(body) > 0 && body[0] == '{' {
		rows = make([]schema.Autoprimary, 1)
		err = json.Unmarshal(body, &rows[0])
	} else {
		err = json.Unmarshal(body, &rows)
	}
	if err != nil || rows == nil {
		return nil, r, ErrInvalidResponse
	}
	out := make([]Autoprimary, len(rows))
	for i, x := range rows {
		if x.IP == "" || x.Nameserver == "" {
			return nil, r, ErrInvalidResponse
		}
		out[i] = AutoprimaryFromSchema(x)
	}
	return out, r, nil
}

func (c *AutoprimaryClient) Create(ctx context.Context, o Autoprimary) (*Response, error) {
	if _, err := netip.ParseAddr(o.IP); err != nil || !validID(o.Nameserver) {
		return nil, errInput
	}
	return c.client.do(ctx, "POST", c.client.serverPath()+"/autoprimaries", o, nil, 201)
}

func (c *AutoprimaryClient) Delete(ctx context.Context, ip, nameserver string) (*Response, error) {
	if _, err := netip.ParseAddr(ip); err != nil || !validID(nameserver) {
		return nil, errInput
	}
	return c.client.do(ctx, "DELETE", c.client.serverPath()+"/autoprimaries/"+url.PathEscape(ip)+"/"+url.PathEscape(nameserver), nil, nil, 204)
}
