#!/bin/sh
# Builds the wasm counter and serves the hybrid page on http://127.0.0.1:4020,
# or on the port given as the first argument.
# Run inside this directory's devbox: devbox run ./hybrid.sh
set -eu
port=${1:-4020}
here=$(cd "$(dirname "$0")" && pwd)
site=$(mktemp -d)
trap 'rm -rf "$site"' EXIT
cd "$here/_experiments/poc"
tinygo build -target=wasm -no-debug -o "$site/counter.wasm" ./counter
cp "$(tinygo env TINYGOROOT)/targets/wasm_exec.js" "$site/"
cd "$here/_experiments/hybrid"
go run . -wasm "$site" -addr "127.0.0.1:$port"
