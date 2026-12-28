//go:build integration

package integration

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/contentways/pdns-go/pdns"
)

func TestAuthoritative(t *testing.T) {
	base := os.Getenv("PDNS_TEST_URL")
	if !strings.HasPrefix(base, "http://127.0.0.1:") {
		t.Fatal("use hack/integration.sh")
	}
	c, err := pdns.NewClient(pdns.WithBaseURL(base), pdns.WithTimeout(5*time.Second), pdns.WithAPIKey(os.Getenv("PDNS_AUTH_API_KEY")))
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	servers, _, err := c.Server.List(ctx)
	if err != nil || len(servers) != 1 {
		t.Fatal("discovery", err)
	}
	z, _, err := c.Zone.Create(ctx, pdns.ZoneCreateOpts{Name: "sdk.test.", Kind: "Native", Nameservers: []string{"ns.sdk.test."}})
	if err != nil {
		t.Fatal("zone creation", err)
	}
	for _, set := range []pdns.RRSet{
		{Name: "www.sdk.test.", Type: "AAAA", TTL: 60, Records: []pdns.Record{{Content: "2001:db8::1"}}},
		{Name: "www.sdk.test.", Type: "A", TTL: 60, Records: []pdns.Record{{Content: "192.0.2.1"}, {Content: "192.0.2.2"}}},
	} {
		if _, err = c.RRSet.Replace(ctx, z.ID, set); err != nil {
			t.Fatal("replace", err)
		}
		got, _, err := c.Zone.GetByID(ctx, z.ID, pdns.ZoneGetOpts{})
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, s := range got.RRSets {
			if s.Equal(set) {
				found = true
			}
		}
		if !found {
			t.Fatal("missing rrset", set.Type)
		}
	}
	if _, err = c.RRSet.Delete(ctx, z.ID, "www.sdk.test.", "A"); err != nil {
		t.Fatal("delete RRset", err)
	}
	got, _, err := c.Zone.GetByID(ctx, z.ID, pdns.ZoneGetOpts{})
	if err != nil {
		t.Fatal(err)
	}
	sibling := false
	for _, s := range got.RRSets {
		if s.Name != "www.sdk.test." {
			continue
		}
		if s.Type == "A" {
			t.Fatal("A still present")
		}
		if s.Type == "AAAA" && len(s.Records) == 1 && s.Records[0].Content == "2001:db8::1" {
			sibling = true
		}
	}
	if !sibling {
		t.Fatal("AAAA lost")
	}
	exercise(t, ctx, c, z.ID)
	exerciseViews(t, c, z.ID)
	if _, err = c.Zone.Delete(ctx, z.ID); err != nil {
		t.Fatal("delete zone", err)
	}
	if _, _, err = c.Zone.GetByID(ctx, z.ID, pdns.ZoneGetOpts{}); !pdns.IsNotFound(err) {
		t.Fatal("expected 404", err)
	}
}
