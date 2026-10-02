# Research behind the note on TinyGo and WebAssembly

This directory holds the scripts, the experiments and the results of
2026-09-29. The note `../tinygo-wasm.md` draws its facts from them.

## The files

| File | Content |
|-|-|
| `devbox.json`, `devbox.lock` | TinyGo 0.42.0 and Go 1.27.1 from nixpkgs-unstable, node and wasmtime |
| `probe.sh` | builds a blank import of each package for `-target=wasm` |
| `tests.sh` | runs the tests of each package natively, under js/wasm and under wasip1 |
| `run-poc.sh` | builds the experiments with both compilers and runs them under node |
| `serve.sh` | builds the counter with TinyGo and serves its browser page on http://127.0.0.1:8090 |
| `hybrid.sh` | builds the counter with TinyGo and runs the hybrid page's server on http://127.0.0.1:4020, or on the port given as its argument |
| `_experiments/probes` | the module of `probe.sh`, with the real gorilla/websocket |
| `_experiments/poc` | the module of the wasm experiments, with gorilla/websocket replaced by `stubws` |
| `_experiments/hybrid` | the module of the hybrid page's server, with the real gorilla/websocket |
| `results/` | the output of the scripts on 2026-09-29 |

## The experiments

| Directory | Content |
|-|-|
| `poc/on` | calls `live.On` for a method value and prints the event name or the panic |
| `poc/counter` | the counter of `e2e/support` behind `liveTemplHandle`, a JavaScript function that answers Phoenix frames |
| `poc/core` | a counter on `tree` and `wire` alone |
| `poc/web` | the counter's browser page, with a renderer for flat and nested trees |
| `poc/serve` | the static file server of `serve.sh` |
| `hybrid` | a live page of a live-templ server, with the wasm counter as a nested live view, and `boot.js`, the transport that routes the frames |

The `counter*.go` files in `poc/counter` are copies from `e2e/support` of
2026-09-29, with the `live.On` calls replaced by literal event names.
`page.go` and `frames.go` hold shorter copies of three unexported parts of
`live`: `livePage`, `messageOf` and `framesOf`. The copies leave out nested
components, form values, tokens, pushes and warnings. `process.go` answers
the frames of a topic like live's socket loop: a join starts a fresh
interpreter, and a leave ends it.

`page_templ.go` and `page_live.go` in `hybrid` come from livegen, run from
the repository root:

    go run ./cmd/livegen notes/tinygo-wasm-research/_experiments/hybrid

## Running the scripts

Every module points `github.com/bilus/live-templ` at
`/Users/bilus/dev/bilus/live-templ2`, so every script builds the current
working tree. A script runs inside this directory's devbox:

    devbox run ./probe.sh

`devbox run` starts in this directory, and each script finds its paths from
its own location. `results/size-counter-tinygo.txt` comes from
`tinygo build -target=wasm -size=full -o /dev/null ./counter`, run in
`_experiments/poc`. The devbox here has no TinyGo 0.41.1, so
`results/probes-0.41.1.txt` cannot be rerun from it. Its header names the
setup of that run.
