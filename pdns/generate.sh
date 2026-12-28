#!/bin/sh
set -eu
go run ../internal/modelgen
tool() { go tool -modfile=../tools/go.mod "$@"; }
for name in Server Zone RRSet Cache Config Statistics Search Metadata CryptoKey TSIGKey Autoprimary; do
  file=$(echo "$name" | tr '[:upper:]' '[:lower:]')
  tool ifacemaker -f "$file.go" -s "${name}Client" -i "I${name}Client" -p pdns -o "zz_${file}_client_iface.go"
done
tool gowrap gen -g -p . -i converter -t ./schema.tmpl -o zz_schema.go
tool goverter gen .
