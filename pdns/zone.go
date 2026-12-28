package pdns

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"

	"github.com/contentways/pdns-go/pdns/schema"
)

type ZoneClient struct{ client *Client }
type Zone struct {
	RecordCount, LastCheck                                                             *int64
	ID, Name, Type, URL, Kind, Account, Catalog, SOAEdit, SOAEditAPI, NSEC3Param, Zone string
	DNSSEC, Presigned, APIRectify, NSEC3Narrow                                         bool
	Serial, EditedSerial, NotifiedSerial                                               int64
	Nameservers, Masters, MasterTSIGKeyIDs, SlaveTSIGKeyIDs                            []string
	RRSets                                                                             []RRSet
}

type ZoneListOpts struct {
	Zone   string
	DNSSEC *bool
}

type ZoneGetOpts struct {
	RecordCount, IncludeDisabled *bool
	RRSets                       *bool
	RRSetName, RRSetType         string
}

type ZoneCreateOpts struct {
	RelaxedContentParsing *bool    `json:"-"`
	ReturnRRSets          *bool    `json:"-"`
	Name                  string   `json:"name"`
	Kind                  string   `json:"kind"`
	Masters               []string `json:"masters,omitempty"`
	Nameservers           []string `json:"nameservers,omitempty"`
	Account               string   `json:"account,omitempty"`
	DNSSEC                *bool    `json:"dnssec,omitempty"`
	APIRectify            *bool    `json:"api_rectify,omitempty"`
}

type ZoneUpdateOpts struct {
	Kind       *string   `json:"kind,omitempty"`
	Masters    *[]string `json:"masters,omitempty"`
	Account    *string   `json:"account,omitempty"`
	Catalog    *string   `json:"catalog,omitempty"`
	DNSSEC     *bool     `json:"dnssec,omitempty"`
	APIRectify *bool     `json:"api_rectify,omitempty"`
	NSEC3Param *string   `json:"nsec3param,omitempty"`
	SOAEdit    *string   `json:"soa_edit,omitempty"`
	SOAEditAPI *string   `json:"soa_edit_api,omitempty"`
}

func validKind(s string) bool {
	switch s {
	case "Native", "Master", "Slave", "Producer", "Consumer":
		return true
	}
	return false
}

func absolute(s string) bool {
	if s == "." {
		return true
	}
	if !strings.HasSuffix(s, ".") || len(s) > 254 || strings.ContainsAny(s, " \r\n\t") {
		return false
	}
	for label := range strings.SplitSeq(s[:len(s)-1], ".") {
		if len(label) == 0 || len(label) > 63 {
			return false
		}
	}
	return true
}

func query(v url.Values) string {
	if len(v) == 0 {
		return ""
	}
	return "?" + v.Encode()
}

// List returns the zone inventory on the configured server.
func (z *ZoneClient) List(ctx context.Context, o ZoneListOpts) ([]Zone, *Response, error) {
	v := url.Values{}
	if o.Zone != "" {
		v.Set("zone", o.Zone)
	}
	if o.DNSSEC != nil {
		if *o.DNSSEC {
			v.Set("dnssec", "true")
		} else {
			v.Set("dnssec", "false")
		}
	}
	var raw []schema.Zone
	r, e := z.client.do(ctx, "GET", z.client.zonesPath()+query(v), nil, &raw, 200)
	if e != nil {
		return nil, r, e
	}
	if raw == nil {
		return nil, r, ErrInvalidResponse
	}
	out := make([]Zone, len(raw))
	for i, x := range raw {
		if x.ID == "" || x.Name == "" {
			return nil, r, ErrInvalidResponse
		}
		out[i] = ZoneFromSchema(x)
	}
	return out, r, nil
}

func (z *ZoneClient) load(ctx context.Context, method, path string, body any, code int) (*Zone, *Response, error) {
	var raw schema.Zone
	r, e := z.client.do(ctx, method, path, body, &raw, code)
	if e != nil {
		return nil, r, e
	}
	if raw.ID == "" || raw.Name == "" {
		return nil, r, ErrInvalidResponse
	}
	result := ZoneFromSchema(raw)
	return &result, r, nil
}

var errZoneID = errors.New("invalid zone ID")

// GetByID retrieves one zone using its opaque PowerDNS ID.
func (z *ZoneClient) GetByID(ctx context.Context, id string, o ZoneGetOpts) (*Zone, *Response, error) {
	if !validID(id) {
		return nil, nil, errZoneID
	}
	v := url.Values{}
	if o.RRSets != nil {
		if *o.RRSets {
			v.Set("rrsets", "true")
		} else {
			v.Set("rrsets", "false")
		}
	}
	if o.RecordCount != nil {
		v.Set("record_count", strconv.FormatBool(*o.RecordCount))
	}
	if o.IncludeDisabled != nil {
		v.Set("include_disabled", strconv.FormatBool(*o.IncludeDisabled))
	}
	if o.RRSetName != "" {
		v.Set("rrset_name", o.RRSetName)
	}
	if o.RRSetType != "" {
		v.Set("rrset_type", o.RRSetType)
	}
	return z.load(ctx, "GET", z.client.zonePath(id)+query(v), nil, 200)
}

// Create provisions a zone without overwriting existing zones.
func (z *ZoneClient) Create(ctx context.Context, o ZoneCreateOpts) (*Zone, *Response, error) {
	if !absolute(o.Name) || !validKind(o.Kind) {
		return nil, nil, errors.New("expected an absolute zone name and supported kind")
	}
	if o.Kind == "Slave" || o.Kind == "Consumer" {
		if len(o.Masters) == 0 {
			return nil, nil, errors.New("missing masters")
		}
	} else if len(o.Nameservers) == 0 {
		return nil, nil, errors.New("missing nameservers")
	}
	for _, ns := range o.Nameservers {
		if !absolute(ns) {
			return nil, nil, errors.New("expected absolute nameserver")
		}
	}
	for _, m := range o.Masters {
		if strings.TrimSpace(m) == "" {
			return nil, nil, errors.New("empty master")
		}
	}
	v := url.Values{}
	if o.ReturnRRSets != nil {
		v.Set("rrsets", strconv.FormatBool(*o.ReturnRRSets))
	}
	if o.RelaxedContentParsing != nil {
		v.Set("relaxed_content_parsing", strconv.FormatBool(*o.RelaxedContentParsing))
	}
	return z.load(ctx, "POST", z.client.zonesPath()+query(v), o, 201)
}

// Update changes zone settings without modifying RRsets.
func (z *ZoneClient) Update(ctx context.Context, id string, o ZoneUpdateOpts) (*Response, error) {
	if !validID(id) {
		return nil, errZoneID
	}
	if o == (ZoneUpdateOpts{}) || o.Kind != nil && !validKind(*o.Kind) {
		return nil, errors.New("invalid zone update")
	}
	return z.client.do(ctx, "PUT", z.client.zonePath(id), o, nil, 204)
}

// Delete removes a zone and all of its records.
func (z *ZoneClient) Delete(ctx context.Context, id string) (*Response, error) {
	if !validID(id) {
		return nil, errZoneID
	}
	return z.client.do(ctx, "DELETE", z.client.zonePath(id), nil, nil, 204)
}

// Notify asks the server to send notifications to secondaries.
func (z *ZoneClient) Notify(ctx context.Context, id string) (*Response, error) {
	if !validID(id) {
		return nil, errZoneID
	}
	return z.client.do(ctx, "PUT", z.client.zonePath(id)+"/notify", nil, nil, 200)
}

// AXFRRetrieve requests retrieval from the configured primary.
func (z *ZoneClient) AXFRRetrieve(ctx context.Context, id string) (*Response, error) {
	if !validID(id) {
		return nil, errZoneID
	}
	return z.client.do(ctx, "PUT", z.client.zonePath(id)+"/axfr-retrieve", nil, nil, 200)
}

// Export returns the zone in master file format.
func (z *ZoneClient) Export(ctx context.Context, id string) (string, *Response, error) {
	if !validID(id) {
		return "", nil, errZoneID
	}
	var text plainText
	r, err := z.client.do(ctx, "GET", z.client.zonePath(id)+"/export", nil, &text, 200)
	return string(text), r, err
}

// Rectify requests DNSSEC rectification of a zone.
func (z *ZoneClient) Rectify(ctx context.Context, id string) (string, *Response, error) {
	if !validID(id) {
		return "", nil, errZoneID
	}
	var text plainText
	r, err := z.client.do(ctx, "PUT", z.client.zonePath(id)+"/rectify", nil, &text, 200)
	return string(text), r, err
}
