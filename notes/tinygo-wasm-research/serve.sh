#!/bin/sh
# Builds the counter with TinyGo and serves its page on http://127.0.0.1:8090.
# Run inside this directory's devbox: devbox run ./serve.sh
set -eu
here=$(cd "$(dirname "$0")" && pwd)
site=$(mktemp -d)
trap 'rm -rf "$site"' EXIT
cd "$here/_experiments/poc"
tinygo build -target=wasm -no-debug -o "$site/counter.wasm" ./counter
cp web/index.html web/page.js "$site/"
cp "$(tinygo env TINYGOROOT)/targets/wasm_exec.js" "$site/"
go run ./serve -dir "$site" -addr 127.0.0.1:8090
