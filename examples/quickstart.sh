#!/usr/bin/env bash
# hash (Go): emit bindings -> validate -> run via urirun.
set -euo pipefail
cd "$(dirname "$0")/.."
[ -x ./urirun-connector-hash ] || go build -o urirun-connector-hash .
export PATH="$PWD:$PATH"          # the built binary is the console-script the argv calls
B=/tmp/hash.bindings.json
./urirun-connector-hash bindings > "$B"
urirun validate "$B"
urirun compile "$B" --out /tmp/hash.reg.json >/dev/null
echo "== run hash://host/text/query/sha256 =="
urirun run 'hash://host/text/query/sha256' /tmp/hash.reg.json --payload '{"text":"ifuri"}' --execute --allow 'hash://*'
