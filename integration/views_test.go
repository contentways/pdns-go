//go:build integration

package integration

import (
	"net/netip"
	"os"
	"slices"
	"testing"

	"github.com/contentways/pdns-go/pdns"
)

func exerciseViews(t *testing.T, c *pdns.Client, id string) {
	ctx := t.Context()
	version := os.Getenv("PDNS_TEST_VERSION")
	caps, err := c.DetectCapabilities(ctx, id)
	if err != nil {
		t.Fatal("detect", err)
	}
	t.Logf("views=%v networks=%v record_count=%v last_check=%v", caps.Views, caps.Networks, *caps.RecordCount, *caps.LastCheck)
	if version == "5.2.0-alpha2" {
		testChanges(t, c, id)
	}
	if os.Getenv("PDNS_TEST_BACKEND") != "lmdb" {
		return
	}
	if !caps.Views || !caps.Networks {
		t.Fatal("missing collection endpoints")
	}
	if _, err = c.View.AddZone(ctx, "internal", "sdk.test."); err != nil {
		t.Fatal("view add", err)
	}
	names, _, err := c.View.List(ctx)
	if err != nil || !slices.Contains(names, "internal") {
		t.Fatal("views", names, err)
	}
	view, _, err := c.View.Get(ctx, "internal")
	if err != nil || !slices.Contains(view.Zones, "sdk.test.") {
		t.Fatal("view membership", view, err)
	}
	for _, prefix := range []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24"), netip.MustParsePrefix("2001:db8::/32")} {
		if _, err = c.Network.SetView(ctx, prefix, "internal"); err != nil {
			t.Fatal("network set", err)
		}
		network, _, err := c.Network.Get(ctx, prefix)
		if err != nil || network.View != "internal" || network.Network != prefix.String() {
			t.Fatal("network", network, err)
		}
		networks, _, err := c.Network.List(ctx)
		if err != nil || len(networks) != 1 || networks[0] != *network {
			t.Fatal("networks", networks, err)
		}
		if _, err = c.Network.ClearView(ctx, prefix); err != nil {
			t.Fatal("clear", err)
		}
	}
	if _, err = c.View.RemoveZone(ctx, "internal", id); err != nil {
		t.Fatal("remove", err)
	}
	if version == "5.2.0-alpha2" {
		z, _, e := c.Zone.GetByID(ctx, id, pdns.ZoneGetOpts{IncludeDisabled: new(false), RecordCount: new(true)})
		if e != nil || z.RecordCount == nil || *z.RecordCount < 1 {
			t.Fatal("record count", e)
		}
	}
}

func testChanges(t *testing.T, c *pdns.Client, id string) {
	t.Helper()
	ctx := t.Context()
	name := "changes.sdk.test."
	a := pdns.Record{Content: "192.0.2.10"}
	b := pdns.Record{Content: "192.0.2.11"}
	set := pdns.RRSet{Name: name, Type: "A", TTL: 60, Records: []pdns.Record{a}}
	opts := pdns.RRSetChangeOpts{RelaxedContentParsing: new(false)}
	if _, err := c.RRSet.ReplaceWithOptions(ctx, id, set, opts); err != nil {
		t.Fatal(err)
	}
	opts.WriteUnchanged = new(false)
	if _, err := c.RRSet.ExtendWithOptions(ctx, id, name, "A", 60, b, opts); err != nil {
		t.Fatal(err)
	}
	verify := func(want pdns.RRSet) {
		t.Helper()
		z, _, err := c.Zone.GetByID(ctx, id, pdns.ZoneGetOpts{RRSetName: name, RRSetType: "A"})
		if err != nil || len(z.RRSets) != 1 || !z.RRSets[0].Equal(want) {
			t.Fatal("unexpected membership or TTL", err)
		}
	}
	both := set
	both.Records = []pdns.Record{a, b}
	verify(both)
	opts.WriteUnchanged = new(true)
	if _, err := c.RRSet.PruneWithOptions(ctx, id, name, "A", b, opts); err != nil {
		t.Fatal(err)
	}
	verify(set)
}
