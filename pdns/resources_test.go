package pdns

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestResourceRequests(t *testing.T) {
	ctx := t.Context()
	for _, tc := range []struct {
		request, body, reply string
		status               int
		run                  func(*Client) error
	}{
		{"GET /config/a%2Fb", "", `{"name":"a/b","value":"ok"}`, 200, func(c *Client) error {
			v, _, e := c.Config.Get(ctx, "a/b")
			if e == nil && v.Value != "ok" {
				t.Fatal(v)
			}
			return e
		}},
		{"GET /statistics?includerings=false&statistic=udp-queries", "", `[{"name":"a","value":"42"},{"name":"b","size":"10","value":[{"name":"x","value":"1"}]},{"name":"c","size":20,"value":[]}]`, 200, func(c *Client) error {
			v, _, e := c.Statistics.List(ctx, StatisticsOpts{Statistic: "udp-queries", IncludeRings: new(false)})
			if e == nil && (len(v) != 3 || v[0].Value != "42" || v[1].Size != 10 || len(v[1].Items) != 1 || v[2].Size != 20) {
				t.Fatal(v)
			}
			return e
		}},
		{"GET /search-data?max=5&object_type=zone&q=a%26b", "", `[{"object_type":"zone","zone_id":"id"}]`, 200, func(c *Client) error {
			v, _, e := c.Search.List(ctx, SearchOpts{Query: "a&b", Max: 5, ObjectType: "zone"})
			if e == nil && (len(v) != 1 || v[0].ZoneID != "id") {
				t.Fatal(v)
			}
			return e
		}},
		{"PUT /cache/flush?domain=example.", "", `{"count":3,"result":"ok"}`, 200, func(c *Client) error {
			v, _, e := c.Cache.Flush(ctx, "example.")
			if e == nil && v.Count != 3 {
				t.Fatal(v)
			}
			return e
		}},
		{"GET /autoprimaries", "", `{"ip":"192.0.2.1","nameserver":"ns.example."}`, 200, func(c *Client) error {
			v, _, e := c.Autoprimary.List(ctx)
			if e == nil && len(v) != 1 {
				t.Fatal(v)
			}
			return e
		}},
		{"POST /zones/id/metadata", `{"kind":"TEST","metadata":["one"]}`, "", 204, func(c *Client) error {
			_, e := c.Metadata.Create(ctx, "id", Metadata{Kind: "TEST", Metadata: []string{"one"}})
			return e
		}},
		{"PUT /zones/id/cryptokeys/1", `{"active":false}`, "", 204, func(c *Client) error {
			_, e := c.CryptoKey.Update(ctx, "id", 1, CryptoKeyUpdateOpts{Active: new(false)})
			return e
		}},
		{"GET /tsigkeys/a%2Fb", "", `{"id":"a/b","key":"secret-value"}`, 200, func(c *Client) error {
			k, _, e := c.TSIGKey.GetByID(ctx, "a/b")
			if e == nil && (k.Key != "secret-value" || strings.Contains(fmt.Sprintf("%#v", k), "secret-value")) {
				t.Fatal("secret handling")
			}
			return e
		}},
		{"PUT /zones/id/notify", "", "", 200, func(c *Client) error { _, e := c.Zone.Notify(ctx, "id"); return e }},
		{"PUT /zones/id/axfr-retrieve", "", "", 200, func(c *Client) error { _, e := c.Zone.AXFRRetrieve(ctx, "id"); return e }},
		{"GET /zones/id/export", "", `"zone data"`, 200, func(c *Client) error {
			v, _, e := c.Zone.Export(ctx, "id")
			if v != "zone data" {
				t.Fatal(v)
			}
			return e
		}},
		{"PUT /zones/id/rectify", "", `{"result":"Rectified"}`, 200, func(c *Client) error {
			v, _, e := c.Zone.Rectify(ctx, "id")
			if v != "Rectified" {
				t.Fatal(v)
			}
			return e
		}},
		{"PATCH /zones/id", `{"rrsets":[{"name":"example.","type":"A","changetype":"EXTEND","ttl":60,"records":[{"content":"192.0.2.2","disabled":false}]}]}`, "", 204, func(c *Client) error {
			_, e := c.RRSet.Extend(ctx, "id", "example.", "A", 60, Record{Content: "192.0.2.2"})
			return e
		}},
		{"PATCH /zones/id", `{"rrsets":[{"name":"example.","type":"A","changetype":"PRUNE","ttl":0,"records":[{"content":"192.0.2.2","disabled":false}]}]}`, "", 204, func(c *Client) error {
			_, e := c.RRSet.Prune(ctx, "id", "example.", "A", Record{Content: "192.0.2.2"})
			return e
		}},
	} {
		t.Run(tc.request, func(t *testing.T) {
			c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
				b, _ := io.ReadAll(r.Body)
				got := r.Method + " " + strings.TrimPrefix(r.RequestURI, "/dns/api/v1/servers/localhost")
				if got != tc.request || string(b) != tc.body {
					t.Errorf("%s %s", got, b)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.reply)
			}, WithServerID(""))
			if err := tc.run(c); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestDiagnosticError(t *testing.T) {
	c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dns/api/v1/error" {
			t.Error(r.URL.Path)
		}
		w.WriteHeader(422)
	})
	_, err := c.Error(t.Context())
	var api *APIError
	if !errors.As(err, &api) || api.StatusCode != 422 {
		t.Fatal(err)
	}
}
