#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GOWORK=off
cd "$tmp"
go mod init example.org/consumer
go mod edit -replace "github.com/contentways/pdns-go=$root"
go get github.com/contentways/pdns-go/pdns@v0.0.0
cat > main.go <<'GO'
package main

import (
 "os"
 "github.com/contentways/pdns-go/pdns"
)
func main(){
 client,err:=pdns.NewClient(pdns.WithBaseURL("https://example.test"),pdns.WithServerID(os.Getenv("PDNS_SERVER_ID")),pdns.WithAPIKey("example"))
 if err!=nil{panic(err)}
 var _ pdns.IZoneClient=&client.Zone
 var _ pdns.IRRSetClient=&client.RRSet
}
GO
go build -mod=readonly .
