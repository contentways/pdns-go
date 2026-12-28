//go:build integration

package integration

import (
	"context"
	"os"
	"testing"

	"github.com/contentways/pdns-go/pdns"
)

func check(t *testing.T, what string, err error) {
	t.Helper()
	if err != nil {
		t.Errorf("%s: %v", what, err)
	}
}

func exercise(t *testing.T, ctx context.Context, c *pdns.Client, id string) {
	_, _, e := c.Server.GetByID(ctx, "localhost")
	check(t, "server", e)
	setting, _, e := c.Config.Lookup(ctx, "allow-axfr-ips")
	if e != nil || setting == nil {
		t.Fatal("lookup", e)
	}
	_, _, e = c.Config.Get(ctx, "allow-axfr-ips")
	if !pdns.IsNotFound(e) {
		check(t, "setting", e)
	} else {
		t.Log("single setting endpoint unavailable")
	}
	_, _, e = c.Statistics.List(ctx, pdns.StatisticsOpts{IncludeRings: new(true)})
	check(t, "statistics", e)
	_, _, e = c.Search.List(ctx, pdns.SearchOpts{Query: "sdk.test.", Max: 10})
	check(t, "search", e)
	_, _, e = c.Cache.Flush(ctx, "sdk.test.")
	check(t, "flush", e)
	_, _, e = c.Zone.Export(ctx, id)
	check(t, "export", e)
	_, _, e = c.Zone.List(ctx, pdns.ZoneListOpts{})
	check(t, "zones", e)
	_, e = c.Zone.Update(ctx, id, pdns.ZoneUpdateOpts{Account: new("demo")})
	check(t, "update", e)
	if os.Getenv("PDNS_TEST_BACKEND") == "sqlite" {
		_, _, e = c.Autoprimary.List(ctx)
		check(t, "primaries", e)
		a := pdns.Autoprimary{IP: "192.0.2.1", Nameserver: "ns.sdk.test.", Account: "test"}
		_, e = c.Autoprimary.Create(ctx, a)
		check(t, "primary create", e)
		_, e = c.Autoprimary.Delete(ctx, a.IP, a.Nameserver)
		check(t, "primary delete", e)
	}
	m := pdns.Metadata{Kind: "X-TEST", Metadata: []string{"one"}}
	_, e = c.Metadata.Create(ctx, id, m)
	check(t, "metadata create", e)
	_, _, e = c.Metadata.List(ctx, id)
	check(t, "metadata list", e)
	_, _, e = c.Metadata.Get(ctx, id, m.Kind)
	check(t, "metadata get", e)
	m.Metadata = []string{"two"}
	_, _, e = c.Metadata.Update(ctx, id, m)
	check(t, "metadata update", e)
	_, e = c.Metadata.Delete(ctx, id, m.Kind)
	check(t, "metadata delete", e)
	k, _, e := c.TSIGKey.Create(ctx, pdns.TSIGKeyCreateOpts{Name: "test-key.", Algorithm: "hmac-sha256"})
	check(t, "tsig create", e)
	if e == nil {
		_, _, e = c.TSIGKey.List(ctx)
		check(t, "tsig list", e)
		if os.Getenv("PDNS_TEST_VERSION") == "5.2.0-alpha2" {
			variant, _, err := c.TSIGKey.GetByAlgorithm(ctx, k.ID, k.Algorithm)
			if err != nil || variant.ID != k.ID {
				t.Fatal("get TSIG by algorithm", err)
			}
			_, err = c.TSIGKey.DeleteByAlgorithm(ctx, k.ID, k.Algorithm)
			check(t, "delete TSIG by algorithm", err)
			_, _, err = c.TSIGKey.GetByAlgorithm(ctx, k.ID, k.Algorithm)
			if !pdns.IsNotFound(err) {
				t.Fatal("expected TSIG deletion", err)
			}
		} else {
			_, _, e = c.TSIGKey.GetByID(ctx, k.ID)
			check(t, "tsig get", e)
			_, _, e = c.TSIGKey.Update(ctx, k.ID, pdns.TSIGKeyUpdateOpts{Algorithm: new("hmac-sha512")})
			check(t, "tsig update", e)
			_, e = c.TSIGKey.Delete(ctx, k.ID)
			check(t, "tsig delete", e)
		}
	}
	key, _, e := c.CryptoKey.Create(ctx, id, pdns.CryptoKeyCreateOpts{KeyType: "csk", Active: true, Algorithm: "ECDSAP256SHA256"})
	check(t, "crypto create", e)
	if e == nil {
		_, _, e = c.CryptoKey.List(ctx, id)
		check(t, "crypto list", e)
		_, _, e = c.CryptoKey.GetByID(ctx, id, key.ID)
		check(t, "crypto get", e)
		_, _, e = c.Zone.Rectify(ctx, id)
		check(t, "rectify", e)
		_, e = c.CryptoKey.Update(ctx, id, key.ID, pdns.CryptoKeyUpdateOpts{Active: new(false)})
		check(t, "crypto update", e)
		_, e = c.CryptoKey.Delete(ctx, id, key.ID)
		check(t, "crypto delete", e)
	}
}
