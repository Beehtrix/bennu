#!/bin/sh
# Builds the experiments with TinyGo and Go, runs them under node, prints sizes.
# Run inside this directory's devbox: devbox run ./run-poc.sh
set -u
here=$(cd "$(dirname "$0")" && pwd)
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
tinygo_exec="$(tinygo env TINYGOROOT)/targets/wasm_exec.js"
go_exec="$(go env GOROOT)/lib/wasm/wasm_exec.js"
cd "$here/_experiments/poc"

for cmd in on counter core; do
  echo "== $cmd, TinyGo $(tinygo version | cut -d' ' -f3)"
  tinygo build -target=wasm -no-debug -o "$out/$cmd-tinygo.wasm" ./$cmd && node $cmd/run.js "$tinygo_exec" "$out/$cmd-tinygo.wasm" 2>&1 | grep -v -E '^\s+at |^$'
  echo "== $cmd, $(go version | cut -d' ' -f3)"
  GOOS=js GOARCH=wasm go build -ldflags=-s -o "$out/$cmd-go.wasm" ./$cmd && node $cmd/run.js "$go_exec" "$out/$cmd-go.wasm" 2>&1
done
echo "== on, $(go version | cut -d' ' -f3), no inlining"
GOOS=js GOARCH=wasm go build -ldflags=-s -gcflags=all=-l -o "$out/on-go-noinline.wasm" ./on && node on/run.js "$go_exec" "$out/on-go-noinline.wasm" 2>&1
echo "== on, native, TinyGo"
tinygo run ./on 2>&1
echo "== on, native, $(go version | cut -d' ' -f3)"
go run ./on 2>&1

echo "== sizes in bytes"
for f in "$out"/counter-*.wasm "$out"/core-*.wasm; do
  printf '%-20s raw %8s  gzip -9 %8s\n' "$(basename "$f")" "$(wc -c < "$f" | tr -d ' ')" "$(gzip -9c "$f" | wc -c | tr -d ' ')"
done
