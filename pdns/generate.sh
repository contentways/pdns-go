#!/bin/sh
set -eu
go run ../internal/modelgen
tool() { go tool -modfile=../tools/go.mod "$@"; }
for name in Server Zone RRSet Cache Config Statistics Search Metadata CryptoKey TSIGKey Autoprimary View Network; do
  file=$(echo "$name" | tr '[:upper:]' '[:lower:]')
  tool ifacemaker -f "$file.go" -s "${name}Client" -i "I${name}Client" -p pdns -o "zz_${file}_client_iface.go"
done
# Keep v0.1 consumer interfaces stable for existing mocks.
tool ifacemaker -f "tsig*.go" -e List -e GetByID -e Create -e Update -e Delete -s TSIGKeyClient -i ITSIGAlgorithmClient -p pdns -o zz_tsig_algorithm_iface.go
tool ifacemaker -f "rrset*.go" -e Replace -e Extend -e Prune -e Delete -s RRSetClient -i IRRSetOptionsClient -p pdns -o zz_rrset_options_iface.go
tool gowrap gen -g -p . -i converter -t ./schema.tmpl -o zz_schema.go
tool goverter gen .
