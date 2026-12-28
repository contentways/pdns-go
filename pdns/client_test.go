package pdns

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var (
	_ ICacheClient       = (*CacheClient)(nil)
	_ IConfigClient      = (*ConfigClient)(nil)
	_ IStatisticsClient  = (*StatisticsClient)(nil)
	_ ISearchClient      = (*SearchClient)(nil)
	_ IMetadataClient    = (*MetadataClient)(nil)
	_ ICryptoKeyClient   = (*CryptoKeyClient)(nil)
	_ ITSIGKeyClient     = (*TSIGKeyClient)(nil)
	_ IAutoprimaryClient = (*AutoprimaryClient)(nil)
	_ IZoneClient        = (*ZoneClient)(nil)
	_ IServerClient      = (*ServerClient)(nil)
	_ IRRSetClient       = (*RRSetClient)(nil)
)

func fixture(t *testing.T, h http.HandlerFunc, opts ...Option) *Client {
	t.Helper()
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	c, e := NewClient(append([]Option{WithBaseURL(s.URL + "/dns/"), WithAPIKey("private-test-key")}, opts...)...)
	if e != nil {
		t.Fatal(e)
	}
	return c
}

func TestDiscovery(t *testing.T) {
	c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "private-test-key" || r.Method != "GET" {
			t.Error("wrong headers or method")
		}
		switch r.RequestURI {
		case "/dns/api/v1/servers":
			_, _ = fmt.Fprint(w, `[{"id":"a/b","daemon_type":"authoritative","extra":true}]`)
		case "/dns/api/v1/servers/a%2Fb":
			_, _ = fmt.Fprint(w, `{"id":"a/b","version":"4.9"}`)
		case "/dns/api/v1/servers/a%2Fb/zones?dnssec=false":
			_, _ = fmt.Fprint(w, `[]`)
		case "/dns/api/v1/servers/a%2Fb/zones":
			_, _ = fmt.Fprint(w, `[{"id":"=2E","name":".","kind":"Native"}]`)
		case "/dns/api/v1/servers/a%2Fb/zones/=2E?rrset_name=example.&rrset_type=TXT":
			_, _ = fmt.Fprint(w, `{"name":".","id":"=2E","rrsets":[{"name":"example.","type":"TXT","ttl":60,"records":[{"content":"hi","disabled":true}]}]}`)
		default:
			t.Errorf("unexpected URI %s", r.RequestURI)
			w.WriteHeader(404)
		}
	}, WithServerID("a/b"))
	ctx := t.Context()
	servers, r, e := c.Server.List(ctx)
	if e != nil || r.StatusCode != 200 || len(servers) != 1 || servers[0].DaemonType != "authoritative" {
		t.Fatal(servers, r, e)
	}
	server, _, e := c.Server.GetByID(ctx, servers[0].ID)
	if e != nil || server.Version != "4.9" {
		t.Fatal(server, e)
	}
	empty, _, e := c.Zone.List(ctx, ZoneListOpts{DNSSEC: new(false)})
	if e != nil || empty == nil || len(empty) != 0 {
		t.Fatal(empty, e)
	}
	zones, _, e := c.Zone.List(ctx, ZoneListOpts{})
	if e != nil || len(zones) != 1 || zones[0].Name != "." || zones[0].Kind != "Native" {
		t.Fatal(zones, e)
	}
	zone, _, e := c.Zone.GetByID(ctx, zones[0].ID, ZoneGetOpts{RRSetName: "example.", RRSetType: "TXT"})
	if e != nil || len(zone.RRSets) != 1 || !zone.RRSets[0].Records[0].Disabled {
		t.Fatal(zone, e)
	}
}

func TestNoCredentialForwarding(t *testing.T) {
	sink := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("followed redirect") }))
	defer sink.Close()
	h := &http.Client{}
	c := fixture(t, func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, sink.URL, http.StatusFound) }, WithHTTPClient(h))
	_, r, e := c.Server.List(t.Context())
	if e == nil || r.StatusCode != 302 || h.CheckRedirect != nil {
		t.Fatal(r, e)
	}
}

func TestErrors(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
		is     func(error) bool
	}{
		{401, "private-test-key", IsUnauthorized}, {403, "private-test-key", IsUnauthorized}, {404, "not json", IsNotFound}, {422, `{"error":"private-test-key"}`, IsValidation},
	} {
		c := fixture(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(tc.status); _, _ = fmt.Fprint(w, tc.body) })
		_, r, e := c.Zone.GetByID(t.Context(), "example.", ZoneGetOpts{})
		if !tc.is(e) || r.StatusCode != tc.status || strings.Contains(e.Error(), "private-test-key") {
			t.Fatal(r, e)
		}
	}
	for _, body := range []string{"", "null", "{}", "[] {}", "private-test-key"} {
		c := fixture(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = fmt.Fprint(w, body) })
		if _, _, e := c.Server.List(t.Context()); !errors.Is(e, ErrInvalidResponse) {
			t.Fatal(body, e)
		}
	}
}

func TestRetries(t *testing.T) {
	var n atomic.Int32
	c := fixture(t, func(w http.ResponseWriter, _ *http.Request) {
		if n.Add(1) == 2 {
			_, _ = fmt.Fprint(w, "[]")
			return
		}
		w.WriteHeader(503)
	}, WithRetries(1))
	_, r, e := c.Server.List(t.Context())
	if e != nil || r.Attempts != 2 {
		t.Fatal(r, e)
	}
	_, r, e = c.Server.List(t.Context())
	if e == nil || r.Attempts != 2 || n.Load() != 4 {
		t.Fatal(r, e)
	}
	_, e = c.Zone.Delete(t.Context(), "example.")
	if e == nil || n.Load() != 5 {
		t.Fatal(e)
	}
}

func TestContext(t *testing.T) {
	c := fixture(t, func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }, WithTimeout(50*time.Millisecond))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, e := c.Server.List(ctx); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	if _, _, e := c.Server.List(t.Context()); !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal(e)
	}
}

func TestZoneWrites(t *testing.T) {
	for _, tc := range []struct {
		method, path, body string
		status             int
	}{
		{"POST", "", `{"name":"example.","kind":"Native","nameservers":["ns.example."]}`, 201},
		{"PUT", "/example.", `{"account":"","dnssec":false}`, 204},
		{"DELETE", "/example.", "", 204},
	} {
		c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			if r.Method != tc.method || r.URL.Path != "/dns/api/v1/servers/localhost/zones"+tc.path || string(b) != tc.body {
				t.Errorf("%s %s %s", r.Method, r.URL.Path, b)
			}
			w.WriteHeader(tc.status)
			if tc.status == 201 {
				_, _ = fmt.Fprint(w, `{"id":"example.","name":"example."}`)
			}
		})
		var e error
		switch tc.method {
		case "POST":
			_, _, e = c.Zone.Create(t.Context(), ZoneCreateOpts{Name: "example.", Kind: "Native", Nameservers: []string{"ns.example."}})
		case "PUT":
			_, e = c.Zone.Update(t.Context(), "example.", ZoneUpdateOpts{Account: new(""), DNSSEC: new(false)})
		case "DELETE":
			_, e = c.Zone.Delete(t.Context(), "example.")
		}
		if e != nil {
			t.Fatal(e)
		}
	}
}

func TestRejectedWrites(t *testing.T) {
	for _, code := range []int{201, 403, 409, 422, 503} {
		var n atomic.Int32
		c := fixture(t, func(w http.ResponseWriter, _ *http.Request) { n.Add(1); w.WriteHeader(code) })
		_, r, e := c.Zone.Create(t.Context(), ZoneCreateOpts{Name: "example.", Kind: "Slave", Masters: []string{"192.0.2.1"}})
		if e == nil || n.Load() != 1 || r.StatusCode != code {
			t.Fatal(r, e)
		}
		if code == 201 && !errors.Is(e, ErrInvalidResponse) {
			t.Fatal(e)
		}
	}
}
