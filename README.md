# pdns-go

Go SDK for the PowerDNS Authoritative HTTP API. The public package is
`github.com/contentways/pdns-go/pdns`. It uses only the Go standard library
at runtime. Development requires Go 1.26.3 or later.

The SDK targets the Authoritative `/api/v1` contract from
OpenAPI 3.1, schema revision `0.0.24`. Schema and daemon versions differ.
Integration tests use Authoritative 4.9.21, 5.0.11, 5.1.8 and 5.2.0-alpha2
with SQLite, plus LMDB with views enabled on the latter two. The alpha
image advertises schema 0.0.23. Fixtures cover the 0.0.24 contract.
Recursor and dnsdist are outside the current scope.

## Installation

Install the public SDK from your Go module directory with Go 1.26.3 or later.
No GitHub credentials or private module configuration are required.
PowerDNS API credentials are only needed when connecting to a server.

```sh
go get github.com/contentways/pdns-go/pdns@v0.2.0
```

## Discover zones

Supply `PDNS_URL` and `PDNS_API_KEY` from the application environment.
`PDNS_SERVER_ID` is optional. Its default is `localhost` when unset or empty.
The SDK itself does not read process environment variables.

```go
client, err := pdns.NewClient(
    pdns.WithBaseURL(os.Getenv("PDNS_URL")),
    pdns.WithAPIKey(os.Getenv("PDNS_API_KEY")),
    pdns.WithServerID(os.Getenv("PDNS_SERVER_ID")),
)
if err != nil {
    return err
}
zones, _, err := client.Zone.List(ctx, pdns.ZoneListOpts{})
if err != nil {
    return err
}
for _, z := range zones {
    fmt.Println(z.ID, z.Name, z.Kind)
}
```

Use HTTPS for remote servers. A reverse proxy prefix is preserved.
The client adds `/api/v1` unless the base URL already ends with it.
`Server.List` and `Server.GetByID` support discovery. Zone operations use
the configured server ID, which defaults to `localhost`. Pass the opaque
ID returned by the API to `Zone.GetByID`, `Update`, `Delete` and RRset
operations. DNS names are absolute and retain the trailing dot. A root
zone named `.` can have an ID such as `=2E`.

## API coverage

All 44 operations in the 27-path snapshot have client entry points.

| Resource | Operations |
| --- | --- |
| Server | List, GetByID |
| Zone | List, GetByID, Create, Update, Delete, Notify, AXFRRetrieve, Export, Rectify |
| RRSet | Replace, Delete, Extend and Prune via zone PATCH |
| Metadata | List, Get, Create, Update, Delete |
| CryptoKey and TSIGKey | List, GetByID, Create, Update, Delete |
| TSIGKey | GetByAlgorithm, DeleteByAlgorithm |
| View | List, Get, AddZone, RemoveZone |
| Network | List, Get, SetView, ClearView |
| Autoprimary | List, Create, Delete |
| Config | List, Get, Lookup |
| Cache, Statistics and Search | Flush, List, List respectively |
| Client | Error requests the diagnostic endpoint |

`Config.Get` uses the individual setting endpoint, which returns 404 on
the tested images. `Config.Lookup` explicitly reads the settings inventory
instead. It returns a nil setting without error when there is no match.
Handle configuration and key material as sensitive data. Never log raw
responses, credentials or key creation options.

## Views and feature detection

```go
caps, err := client.DetectCapabilities(ctx, zone.ID)
if err != nil {
    return err
}
if caps.Views && caps.Networks {
    prefix := netip.MustParsePrefix("192.0.2.0/24")
    if _, err := client.View.AddZone(ctx, "internal", zone.Name); err != nil {
        return err
    }
    _, err = client.Network.SetView(ctx, prefix, "internal")
    return err
}
```

Pass an empty zone ID to probe only the two collections. A 404 marks
a collection unavailable. Authorization and transport errors propagate.
An existing ID also checks for `RecordCount` and `LastCheck` in a zone
response. A nil capability means untested. The probe never reads TSIG
secrets, performs writes or infers support solely from a version string.
SQLite can expose read endpoints while rejecting writes. Use a backend
configured for views. Membership and prefix updates are separate changes.
Pass a masked `netip.Prefix` for writes. `ClearView` removes its mapping.

## Migration from v0.1

Existing methods and generated service interfaces remain available.
Use keyed struct literals for options and resources that gained fields.
`Config.Get` is deprecated. `schema.SearchResult.Variant()` projects known
`object_type` values to typed wire results and returns false for unknown tags.
`GetByAlgorithm` and `DeleteByAlgorithm` require the exact TSIG ID and
algorithm. Unsupported routes return the server error without a broader
fallback. The algorithm-specific methods have a separate `ITSIGAlgorithmClient`.

Use pointer fields in `ZoneGetOpts` for `RecordCount` and `IncludeDisabled`.
`ZoneCreateOpts.RelaxedContentParsing` is a query parameter. For PATCH,
use `RRSetChangeOpts` with `ReplaceWithOptions`, `ExtendWithOptions` or
`PruneWithOptions`. Set `WriteUnchanged` only for EXTEND and PRUNE. Omitted
options leave server defaults intact. PRUNE sends the required TTL field
with zero and preserves the existing TTL on the tested 5.2 alpha.

## Writes

`Zone.Create` accepts an absolute name and a kind. Supply nameservers for
Native, Master and Producer zones, or masters for Slave and Consumer zones.
`Zone.Update` only accepts zone settings. Nil pointers omit fields and
`new(false)` explicitly disables a boolean setting.

```go
_, err := client.RRSet.Replace(ctx, zone.ID, pdns.RRSet{
    Name: "www.example.", Type: "A", TTL: 60,
    Records: []pdns.Record{{Content: "192.0.2.1"}, {Content: "192.0.2.2"}},
})
```

Replace sends the complete record list for one owner and type. Include
every member you wish to keep. Nil comments preserve existing comments,
an explicit empty slice clears them. `RRSet.Delete` removes that whole set
including comments. `RRSet.Equal` ignores order and modification times,
compares owners and types case-insensitively and preserves raw RDATA,
including TXT quoting, MX priority and IPv6 spelling.

Read and replace are separate operations. Concurrent writers can lose
changes. Serialize writes per zone, owner and type or coordinate ownership
before replacing a shared set. `Extend` and `Prune` require server support.
The 5.2 alpha exercises both. Notify and AXFRRetrieve use HTTP fixtures. The container tests do not contact external nameservers.

## Failures and timeouts

```go
zone, response, err := client.Zone.GetByID(ctx, id, pdns.ZoneGetOpts{})
if pdns.IsNotFound(err) {
    return nil // already absent
}
if err != nil {
    return err
}
fmt.Println(zone.Name, response.StatusCode)
```

Use `IsNotFound`, `IsUnauthorized` and `IsValidation` for HTTP errors.
The SDK omits response bodies from errors. Each HTTP attempt defaults
to 30 seconds. Set a context deadline for a total budget. Only GET
requests retry transport errors and HTTP 502, 503 or 504, up to two
additional attempts by default. `WithRetries(0)` disables retries.
Redirects are never followed. Re-read state after an ambiguous write
before deciding whether to submit another change.

## Development

- `api/authoritative.json` contains the upstream PowerDNS OpenAPI contract
  in JSON, retaining its MIT license declaration. `api/authoritative-0.0.15.json`
  preserves the previous Swagger snapshot.
- The generator resolves local component references, combines `allOf` fields
  and projects discriminated `oneOf` search results. It retains the legacy
  record timestamp because 0.0.24 places `modified_at` outside `properties`.
- `internal/modelgen` generates the JSON structs in `pdns/schema`.
- `pdns` contains the public models, transport and concrete resource clients.
  Inject `&client.Zone` into a consumer accepting `pdns.IZoneClient` or a
  narrower interface. See the [examples](examples/example_test.go).
- `tools/go.mod` pins ifacemaker, gowrap and goverter separately from
  application dependencies. Edit the source models and conversion contract,
  then regenerate. Commit the generated files with their sources.

```sh
go generate ./...
go vet ./...
go test -race ./...
```

Unit tests use isolated HTTP servers. The integration harness starts a
digest-pinned disposable Docker container, binds to a random loopback port,
generates a temporary API key and removes the container on exit.

```sh
hack/consumer.sh
hack/integration.sh 4.9.21
hack/integration.sh 5.0.11
hack/integration.sh 5.1.8
hack/integration.sh 5.1.8 lmdb
hack/integration.sh 5.2.0-alpha2
hack/integration.sh 5.2.0-alpha2 lmdb
```

## Releases

Use Conventional Commits. Releaser-pleaser opens a release PR on main
and updates the changelog and `pdns.Version`. Review the version, migration
notes and CI results before merging it. The workflow then publishes the
GitHub release and tag. Verify the tag in a clean consumer module without a
local replace directive.

A separate job uploads the Go race-test report to Codecov using the
`CODECOV_TOKEN` Actions secret or GitHub OIDC when unset. Integration
tests run separately against the pinned container matrix.

Licensed under Apache-2.0.
