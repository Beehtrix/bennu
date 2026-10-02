#!/bin/sh
# Builds a blank import of every package with TinyGo for -target=wasm.
# Run inside this directory's devbox: devbox run ./probe.sh
set -u
here=$(cd "$(dirname "$0")" && pwd)
dir="$here/_experiments/probes"
out=$(mktemp -d)
trap 'rm -rf "$out" "$dir"/p_*' EXIT
cd "$dir"
for p in tree wire component stream form read token message interpreter engine native devchannel \
  live templsrc transform gosrc generator \
  github.com/a-h/templ github.com/a-h/templ/runtime github.com/gorilla/websocket net/http; do
  case $p in
    *.*/* | */*) path=$p ;;
    *) path=github.com/bilus/live-templ/$p ;;
  esac
  name=p_$(echo "$p" | tr '/.' '__')
  mkdir -p "$name"
  printf 'package main\n\nimport _ "%s"\n\nfunc main() {}\n' "$path" > "$name/main.go"
  if tinygo build -target=wasm -no-debug -o "$out/$name.wasm" "./$name" > "$out/$name.log" 2>&1; then
    printf '%-30s ok\n' "$p"
  else
    printf '%-30s FAIL %s\n' "$p" "$(grep -v '^#' "$out/$name.log" | head -1 | sed 's|^.*/src/||; s|^.*/pkg/mod/||' | cut -c1-150)"
  fi
done
