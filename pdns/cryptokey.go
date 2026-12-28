package pdns

import (
	"context"
	"strconv"
)

type CryptoKeyClient struct{ client *Client }
type CryptoKey struct {
	ID, Bits                         int64
	Type, KeyType, Algorithm, DNSKey string
	Active, Published                bool
	DS, CDS                          []string
	PrivateKey                       string `json:"-"`
}

func (CryptoKey) String() string     { return "pdns.CryptoKey{redacted}" }
func (k CryptoKey) GoString() string { return k.String() }

type CryptoKeyCreateOpts struct {
	KeyType    string `json:"keytype"`
	Algorithm  string `json:"algorithm,omitempty"`
	Bits       int64  `json:"bits,omitempty"`
	Active     bool   `json:"active"`
	Published  *bool  `json:"published,omitempty"`
	PrivateKey string `json:"privatekey,omitempty"`
}

type CryptoKeyUpdateOpts struct {
	Active    *bool `json:"active,omitempty"`
	Published *bool `json:"published,omitempty"`
}

func (c *CryptoKeyClient) path(zoneID string, id int64) string {
	return c.client.zonePath(zoneID) + "/cryptokeys/" + strconv.FormatInt(id, 10)
}

func (c *CryptoKeyClient) List(ctx context.Context, zoneID string) ([]CryptoKey, *Response, error) {
	if !validID(zoneID) {
		return nil, nil, errZoneID
	}
	return fetchList(ctx, c.client, c.client.zonePath(zoneID)+"/cryptokeys", CryptoKeyFromSchema)
}

func (c *CryptoKeyClient) GetByID(ctx context.Context, zoneID string, id int64) (*CryptoKey, *Response, error) {
	if !validID(zoneID) || id < 1 {
		return nil, nil, errInput
	}
	return fetchOne(ctx, c.client, "GET", c.path(zoneID, id), nil, 200, CryptoKeyFromSchema)
}

func (c *CryptoKeyClient) Create(ctx context.Context, zoneID string, o CryptoKeyCreateOpts) (*CryptoKey, *Response, error) {
	if !validID(zoneID) || o.KeyType == "" || o.Bits < 0 {
		return nil, nil, errInput
	}
	return fetchOne(ctx, c.client, "POST", c.client.zonePath(zoneID)+"/cryptokeys", o, 201, CryptoKeyFromSchema)
}

func (c *CryptoKeyClient) Update(ctx context.Context, zoneID string, id int64, o CryptoKeyUpdateOpts) (*Response, error) {
	if !validID(zoneID) || id < 1 || o == (CryptoKeyUpdateOpts{}) {
		return nil, errInput
	}
	return c.client.do(ctx, "PUT", c.path(zoneID, id), o, nil, 204)
}

func (c *CryptoKeyClient) Delete(ctx context.Context, zoneID string, id int64) (*Response, error) {
	if !validID(zoneID) || id < 1 {
		return nil, errInput
	}
	return c.client.do(ctx, "DELETE", c.path(zoneID, id), nil, nil, 204)
}
