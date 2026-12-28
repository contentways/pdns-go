package pdns

import (
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"testing"
)

var (
	_ IViewClient          = (*ViewClient)(nil)
	_ INetworkClient       = (*NetworkClient)(nil)
	_ ITSIGAlgorithmClient = (*TSIGKeyClient)(nil)
	_ IRRSetOptionsClient  = (*RRSetClient)(nil)
)

func exchange(t *testing.T, method, path, body string, status int, reply string) *Client {
	t.Helper()
	return fixture(t, func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil || r.Method != method || r.RequestURI != "/dns/api/v1/servers/localhost"+path || string(data) != body {
			t.Errorf("unexpected %s %s %s", r.Method, r.RequestURI, data)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, reply)
	})
}

func TestViewsAndNetworks(t *testing.T) {
	ctx := t.Context()
	c := exchange(t, "GET", "/views/team%2Fprod", "", 200, `{"zones":["example."]}`)
	v, _, err := c.View.Get(ctx, "team/prod")
	if err != nil || len(v.Zones) != 1 || v.Zones[0] != "example." {
		t.Fatal(v, err)
	}
	c = exchange(t, "POST", "/views/team%2Fprod", `{"name":"example."}`, 204, "")
	if _, err = c.View.AddZone(ctx, "team/prod", "example."); err != nil {
		t.Fatal(err)
	}
	c = exchange(t, "DELETE", "/views/team%2Fprod/example.%2Fv", "", 204, "")
	if _, err = c.View.RemoveZone(ctx, "team/prod", "example./v"); err != nil {
		t.Fatal(err)
	}
	prefix := netip.MustParsePrefix("2001:db8::/32")
	path := "/networks/2001:db8::/32"
	c = exchange(t, "PUT", path, `{"view":"prod"}`, 204, "")
	if _, err = c.Network.SetView(ctx, prefix, "prod"); err != nil {
		t.Fatal(err)
	}
	c = exchange(t, "GET", path, "", 200, `{"network":"2001:db8::/32","view":"prod"}`)
	n, _, err := c.Network.Get(ctx, prefix)
	if err != nil || n.View != "prod" || n.Network != prefix.String() {
		t.Fatal(n, err)
	}
	c = exchange(t, "PUT", path, `{"view":""}`, 204, "")
	if _, err = c.Network.ClearView(ctx, prefix); err != nil {
		t.Fatal(err)
	}
}

func TestCapabilities(t *testing.T) {
	c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.RequestURI {
		case "/dns/api/v1/servers/localhost/views":
			_, _ = fmt.Fprint(w, `{"views":[]}`)
		case "/dns/api/v1/servers/localhost/networks":
			_, _ = fmt.Fprint(w, `{"networks":[{"network":"192.0.2.0/24","view":"prod"}]}`)
		case "/dns/api/v1/servers/localhost/zones/example.?record_count=true&rrsets=false":
			_, _ = fmt.Fprint(w, `{"id":"id","name":"example.","record_count":0,"last_check":0}`)
		default:
			t.Error(r.RequestURI)
			w.WriteHeader(404)
		}
	})
	caps, err := c.DetectCapabilities(t.Context(), "example.")
	if err != nil || !caps.Views || !caps.Networks || !*caps.RecordCount || !*caps.LastCheck {
		t.Fatal(caps, err)
	}
	c = fixture(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(404) })
	caps, err = c.DetectCapabilities(t.Context(), "")
	if err != nil || caps.Views || caps.Networks || caps.RecordCount != nil {
		t.Fatal(caps, err)
	}
	for _, path := range []string{"views", "networks", "zones"} {
		c = fixture(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/dns/api/v1/servers/localhost/"+path || r.URL.Path == "/dns/api/v1/servers/localhost/"+path+"/id" {
				w.WriteHeader(403)
				return
			}
			w.WriteHeader(404)
		})
		if _, err = c.DetectCapabilities(t.Context(), "id"); !IsUnauthorized(err) {
			t.Fatal(path, err)
		}
	}
}
func TestZoneOptions(t *testing.T) {
	ctx := t.Context()
	c := exchange(t, "GET", "/zones/id?include_disabled=false&record_count=true", "", 200, `{"id":"id","name":"example.","record_count":1,"last_check":0,"rrsets":[{"write_unchanged":false,"records":[{"modified_at":42}]}]}`)
	z, _, e := c.Zone.GetByID(ctx, "id", ZoneGetOpts{IncludeDisabled: new(false), RecordCount: new(true)})
	if e != nil || *z.RecordCount != 1 || *z.LastCheck != 0 || *z.RRSets[0].WriteUnchanged || z.RRSets[0].Records[0].ModifiedAt != 42 {
		t.Fatal(z, e)
	}
	c = exchange(t, "POST", "/zones?relaxed_content_parsing=false&rrsets=false", `{"name":"example.","kind":"Native","nameservers":["ns.example."]}`, 201, `{"id":"id","name":"example."}`)
	z, _, e = c.Zone.Create(ctx, ZoneCreateOpts{Name: "example.", Kind: "Native", Nameservers: []string{"ns.example."}, ReturnRRSets: new(false), RelaxedContentParsing: new(false)})
	if e != nil || z.RecordCount != nil || z.LastCheck != nil {
		t.Fatal(z, e)
	}
	c = exchange(t, "PATCH", "/zones/id", `{"rrsets":[{"write_unchanged":false,"name":"example.","type":"A","changetype":"EXTEND","ttl":60,"records":[{"content":"192.0.2.1","disabled":false}]}],"relaxed_content_parsing":true}`, 204, "")
	_, e = c.RRSet.ExtendWithOptions(ctx, "id", "example.", "A", 60, Record{Content: "192.0.2.1"}, RRSetChangeOpts{WriteUnchanged: new(false), RelaxedContentParsing: new(true)})
	if e != nil {
		t.Fatal(e)
	}
}
func TestAlgorithmScopedTSIG(t *testing.T) {
	ctx := t.Context()
	path := "/tsigkeys/a%2Fb/hmac-sha256"
	c := exchange(t, "GET", path, "", 200, `{"id":"a/b","algorithm":"hmac-sha256"}`)
	got, _, err := c.TSIGKey.GetByAlgorithm(ctx, "a/b", "hmac-sha256")
	if err != nil || got.Algorithm != "hmac-sha256" {
		t.Fatal(err)
	}
	c = exchange(t, "DELETE", path, "", 404, "")
	if _, err = c.TSIGKey.DeleteByAlgorithm(ctx, "a/b", "hmac-sha256"); !IsNotFound(err) {
		t.Fatal(err)
	}
}
func TestInvalidScope(t *testing.T) {
	c := fixture(t, func(http.ResponseWriter, *http.Request) { t.Error("unexpected request") })
	ctx := t.Context()
	require := func(e error) {
		t.Helper()
		if e == nil {
			t.Fatal("expected validation failure")
		}
	}
	_, _, e := c.View.Get(ctx, "..")
	require(e)
	_, e = c.View.AddZone(ctx, "", "example.")
	require(e)
	_, e = c.View.RemoveZone(ctx, "view", "")
	require(e)
	_, _, e = c.Network.Get(ctx, netip.Prefix{})
	require(e)
	_, e = c.Network.SetView(ctx, netip.MustParsePrefix("192.0.2.0/24"), "")
	require(e)
	_, e = c.Network.ClearView(ctx, netip.MustParsePrefix("192.0.2.1/24"))
	require(e)
	_, _, e = c.TSIGKey.GetByAlgorithm(ctx, "", "sha")
	require(e)
	_, e = c.TSIGKey.DeleteByAlgorithm(ctx, "id", "")
	require(e)
	_, e = c.DetectCapabilities(ctx, "..")
	require(e)
	_, e = c.RRSet.Extend(ctx, "id", "owner.", "A", -1, Record{})
	require(e)
	_, e = c.RRSet.Prune(ctx, "id", "owner.", "A", Record{})
	require(e)
	set := RRSet{Name: "x.", Type: "A", Records: []Record{{Content: "192.0.2.1"}}}
	_, e = c.RRSet.ReplaceWithOptions(ctx, "id", set, RRSetChangeOpts{WriteUnchanged: new(true)})
	require(e)
	set.WriteUnchanged = new(true)
	_, e = c.RRSet.Replace(ctx, "id", set)
	require(e)
}
