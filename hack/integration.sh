#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export PDNS_TEST_VERSION="${1:-4.9.21}"
export PDNS_TEST_BACKEND="${2:-sqlite}"
set --
case "$PDNS_TEST_VERSION" in
  4.9.21) image=powerdns/pdns-auth-49:4.9.21@sha256:f109e995c39df2632583a88214173967523ce3e6fe1fd36d02e0b400e4c03472 ;;
  5.0.11) image=powerdns/pdns-auth-50:5.0.11@sha256:5571317542ae58b9694db14b513eb738b810a99840b402c96cef375ea0e7eae9 ;;
  5.1.8) image=powerdns/pdns-auth-51:5.1.8@sha256:4818a2084b014ac8c2e137a2c16a05ee7e42dc7af062f833ee9d253009bea758 ;;
  5.2.0-alpha2) image=powerdns/pdns-auth-52:5.2.0-alpha2@sha256:3efabc554a77c6687b43305aa2af118150e45e80f8a7dc109e1fff493604e1cb ;;
  *) echo "Unsupported test version" >&2; exit 2 ;;
esac
case "$PDNS_TEST_BACKEND" in
  sqlite) ;;
  lmdb)
    set -- --views=yes --launch=lmdb --lmdb-filename=/tmp/pdns.lmdb --ignore-unknown-settings=gsqlite3-database,gsqlite3-dnssec
    ;;
  *) echo "Unsupported test backend" >&2; exit 2 ;;
esac
export PDNS_AUTH_API_KEY
PDNS_AUTH_API_KEY=$(openssl rand -hex 32)
id=$(docker run --rm -d -e PDNS_AUTH_API_KEY -p 127.0.0.1::8081 "$image" "$@")
trap 'docker rm -fv "$id" >/dev/null' EXIT
port=$(docker port "$id" 8081/tcp)
export PDNS_TEST_URL="http://$port"
for i in {1..60}; do
  if curl --noproxy '*' -fs --max-time 2 -H "X-API-Key: $PDNS_AUTH_API_KEY" "$PDNS_TEST_URL/api/v1/servers" >/dev/null; then
    go test -v -race -count=1 -coverpkg=./pdns -tags integration ./integration
    exit 0
  fi
  sleep 1
done
echo "PowerDNS readiness timeout" >&2
exit 1
