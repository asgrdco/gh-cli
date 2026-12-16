#!/bin/sh
# Build bin/gh.wasm and copy the matching Go wasm runtime next to the JS glue.
set -eu
cd "$(dirname "$0")/.."

out="${1:-bin/gh.wasm}"
mkdir -p "$(dirname "$out")" wasm/computer/vendor

echo "building $out (GOOS=js GOARCH=wasm)"
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "$out" ./cmd/gh

goroot="$(go env GOROOT)"
exec_src="$goroot/lib/wasm/wasm_exec.js"
if [ ! -f "$exec_src" ]; then
  exec_src="$goroot/misc/wasm/wasm_exec.js"
fi
cp "$exec_src" wasm/computer/vendor/wasm_exec.js

bytes=$(wc -c < "$out" | tr -d ' ')
gzip_bytes=$(gzip -c "$out" | wc -c | tr -d ' ')
echo "wrote $out ($bytes bytes, $gzip_bytes gzip)"
echo "wrote wasm/computer/vendor/wasm_exec.js"
node wasm/computer/script/emit-sources.js
