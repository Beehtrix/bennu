# TinyGo and WebAssembly

Status: research of 2026-09-29, not planned. The research asked which parts
of live-templ2 compile with TinyGo for the browser, and whether a wasm module
built from them can answer JavaScript calls with frames in the Phoenix wire
format. The question comes from an idea for live components that run in the
browser, render inside a live page and exchange events with the page's
state.

`tinygo-wasm-research/` holds the scripts, the experiments and their output.
Section 9 lists the sources.

## 1. The toolchain

TinyGo 0.41.1, the version in stable nixpkgs, cannot build the project. It
accepts Go 1.19 to 1.26, and `go.mod` requires Go 1.27. On a copy with
`go.mod` lowered to 1.26, its `net/http` fails to compile for the js target,
and templ imports `net/http`.

TinyGo 0.42.0, released on 2026-09-01, supports Go 1.27 with generic methods
and fixes `net/http` on js. The `devbox.json` of the research directory
installs it from nixpkgs-unstable, with Go 1.27.1, node and wasmtime. Every
result below comes from TinyGo 0.42.0.

## 2. What compiles

`probe.sh` builds a blank import of each package for `-target=wasm`.

| Package | Result |
|-|-|
| tree, wire, component, stream, form, read, token, message, interpreter, engine, native, devchannel | compiles |
| templ, templ/runtime, net/http | compiles |
| gorilla/websocket | fails, since TinyGo's `crypto/tls` has no `Conn.VerifyHostname` |
| live | fails in gorilla/websocket |
| gosrc, templsrc, transform, generator | fail in Go 1.27's `internal/runtime/maps` with `undefined: abi.MapType` |

In a copy of the repository with gorilla/websocket replaced by a stub,
`live` compiles, and so do `live/internal/fixtures` and the program in
`e2e/support`. gosrc, templsrc, transform and generator belong to livegen
and run at build time, so a browser module does not need them.

## 3. What runs

`tests.sh` runs the tests of each package with TinyGo natively, under node
for js/wasm, and under wasmtime for wasip1. The native runs pass in every
package except `live`, which fails to compile on gorilla/websocket.

On wasm32, TinyGo has no `recover`. In v0.42.0, `supportsRecover` in its
`compiler/defer.go` returns false for wasm32, and no flag changes that. A
test that expects a recovered panic ends the whole test binary with a wasm
trap, in `tree`, `component`, `interpreter` and `native`.

TinyGo on wasm has no `runtime.Goexit` either, so `t.Skip` and `t.FailNow`
do not stop a test. A HOLE test in `stream` or `interpreter` calls `t.Skip`,
keeps running and fails on the missing behaviour. Under js/wasm, the tests
also cannot open their `testdata` files. wasip1 has file access.

With those tests skipped, every package except `live` passes under wasip1.

## 4. The problems for a browser module

### live.On reads function names

For each `phx-click`, the generated code calls `live.On(lv, c.Inc)`.
`live.On` takes the method's name from `runtime.FuncForPC` and derives the
event name from it. `component.NewMethodFromFunc` accepts only a name with
the `-fm` suffix of a method value. The experiment `poc/on` gives these
results:

| Build | Name from `runtime.FuncForPC` | `live.On` |
|-|-|-|
| Go 1.27.1, native | `main.(*clicker).Click-fm` | returns `clicker:Click` |
| Go 1.27.1, js/wasm | `main.(*clicker).Click` | panics with `not a method value` |
| Go 1.27.1, js/wasm, `-gcflags=all=-l` | `main.(*clicker).Click-fm` | returns `clicker:Click` |
| TinyGo 0.42.0, native | empty | panics with `not a method value` |
| TinyGo 0.42.0, js/wasm | empty | panics with `not a method value` |

TinyGo's `runtime.FuncForPC` returns nil on every target, and the name of a
nil `Func` is empty. The documentation of `runtime.FuncForPC` in Go says that
for a pc of several inlined functions, the result describes the innermost
function. With inlining on, Go on wasm names the method instead of its method
value wrapper. livegen already writes each handler's name into the dispatch
table as a string literal, such as `"counter:Inc"`.

### TinyGo has no recover on wasm

`interpreter.Handle` and `guard` turn a panic in a mount, a view or a handler
into a `Crash` effect, and `live` answers that effect with a `phx_error`
frame. Under TinyGo on wasm, the panic ends in a wasm trap instead, and the
JavaScript caller gets a `RuntimeError`. `component.MatchKey` relies on
`recover` too, for a row key that panics in the dispatch walk. `poc/on`
recovers the panic of `live.On` under Go on wasm and under native TinyGo,
but not under TinyGo on wasm.

## 5. The proof of concept

`poc/counter` builds the counter of `e2e/support` into a wasm module, with
its two `live.On` calls replaced by literal event names. The module runs
`interpreter.Interpreter` and exposes a JavaScript function,
`liveTemplHandle`, through `js.FuncOf`. The function takes a frame as JSON
text and returns the reply frames as JSON text. `page.go` and `frames.go`
hold shorter copies of `livePage`, `messageOf` and `framesOf`, three
unexported parts of `live`.

`run.js` sends frames in the Phoenix client's format from node:

| Frame from node | Payload of the reply |
|-|-|
| `phx_join` | `{"rendered":{"s":[...],"0":"0","1":"counter:Dec","2":"counter:Inc"},"liveview_version":"1.2.8"}` |
| click on `counter:Inc` | `{"diff":{"0":"1"}}` |
| click on `counter:Inc` | `{"diff":{"0":"2"}}` |
| click on `counter:Dec` | `{"diff":{"0":"1"}}` |

Both compilers give the same replies. The join took 7.3 ms under TinyGo and
9.7 ms under Go, and a click at most 1 ms, on darwin/arm64 with node 26
(`results/poc.txt`). templ also renders the counter's HTML inside the module.

`serve.sh` serves the TinyGo module in a browser page. The page's `page.js`
sends the join and each click through `liveTemplHandle`, joins the statics
and slots of the `rendered` reply into markup, and merges each diff into the
rendered tree. It does not use the Phoenix client, and it renders flat and
nested trees only. In the browser pane of the Claude desktop app, the page
loaded the module and joined in 57 ms.

`poc/core` renders a counter with `tree` and `wire` alone, without templ,
`live` or the interpreter, and returns the `rendered` JSON and the diffs.

## 6. The hybrid page

`hybrid.sh` runs a live-templ server with a live page at `/hybrid`. Its
template renders the server's counter and an empty container for a nested
live view, with the id `wasm-counter` and a `data-phx-parent-id` that names
the page's container. The unmodified Phoenix client joins the page over the
WebSocket, finds the nested container in the reply and joins it on the topic
`lv:wasm-counter`.

`boot.js` gives the client a transport. The transport wraps a real
WebSocket, passes each frame with a topic in `lv:wasm-` to `liveTemplHandle`,
and delivers the module's replies through `onmessage`. Every other frame goes
to the server, the heartbeat included. The client renders and patches both
views with its own code, and a click on the server's counter leaves the
nested view's markup as it was.

The page's frame log, a `pre` element with `phx-update="ignore"`, shows each
frame with its route. After clicks on both counters, it held these frames,
among others:

| Route | Frame |
|-|-|
| `-> server` | `["4","4","lv:phx-61bd0b7b","phx_join",{"url":"http://localhost:4020/hybrid",...}]` |
| `-> wasm` | `["10","10","lv:wasm-counter","phx_join",{"params":{...},"session":"wasm","static":null,"sticky":false}]` |
| `-> server` | `[null,"11","phoenix","heartbeat",{}]` |
| `-> server` | `["4","12","lv:phx-61bd0b7b","event",{"type":"click","event":"hybrid:Inc","value":{"value":""}}]` |
| `-> wasm` | `["10","13","lv:wasm-counter","event",{"type":"click","event":"counter:Inc","value":{"value":""}}]` |

The join of a nested view has no `url`, so the wasm process joins with an
empty URL. `process.go` in `poc/counter` follows live's socket loop: a join
starts a fresh interpreter, and a leave ends it with an empty reply.

The layout of `live` creates the LiveSocket in an inline script and has no
place for a transport. The template therefore loads `wasm_exec.js` and
`boot.js` at its top, so both scripts run during the parse, before the
layout's script. The Phoenix bundle exports read-only getters, so `boot.js`
replaces the global `Phoenix` with a copy whose `Socket` adds the transport.
`containerID` in `page.go` repeats live's unexported `pageID` for the parent
id.

The page's title reads `undefined`. On the mount of the main view, the
client writes the rendered title into `document.title`, and without a
`<title>` element it writes the value as it is. The layout of `live` has no
`<title>` element, and the server sends no title, so every live page of
live-templ2 gets this title.

## 7. Sizes

`run-poc.sh` built these modules on 2026-09-29, TinyGo with `-no-debug` and
Go with `-ldflags=-s`:

| Module | TinyGo 0.42.0 | Go 1.27.1 |
|-|-|-|
| `poc/counter` | 1.68 MB, 608 KB with gzip -9 | 7.73 MB, 2.12 MB with gzip -9 |
| `poc/core` | 1.04 MB, 379 KB with gzip -9 | 4.57 MB, 1.25 MB with gzip -9 |

In the TinyGo counter, Go 1.27's `encoding/json`, which is built on
`encoding/json/v2`, takes 206 KB. The crypto packages, x509, asn1 and
math/big take 119 KB. templ, templ/runtime and `live` import `net/http`,
which imports `crypto/tls` and through it x509. `live` and `token` also
import `crypto/rand`, `crypto/sha256` or `crypto/hmac` directly. The
packages of live-templ2 are small: `wire` takes 10 KB, `interpreter` 7 KB
and `tree` 4 KB (`results/size-counter-tinygo.txt`).

## 8. Consequences for browser components

- interpreter, tree, wire, component, stream and templ compile to wasm and
  run there.
- `live` holds the component API and the transport in one package, so a
  browser build compiles `net/http` and the socket code as well.
- A browser build needs the event names from livegen for as long as
  `live.On` reads function names at run time, on either compiler.
- Under TinyGo, a panic in a handler stops the whole module. A Go 1.27 build
  keeps `recover`, and its counter is about 3.5 times larger after gzip.
- The unmodified Phoenix client runs a view in wasm next to a server view,
  through a transport that routes frames by topic.
- The layout of `live` needs a place for that transport. A nested view also
  needs the page's container id, and `live` keeps `pageID` unexported.
- Messages from the live page to a browser component would need Phoenix
  push events. `VisitPush` in `live/translate.go` has HOLE(3) and does not
  send the payload.

## 9. Sources

- TinyGo 0.42.0 release notes, 2026-09-01:
  https://github.com/tinygo-org/tinygo/releases/tag/v0.42.0
- TinyGo issue 5350 on `net/http` for js:
  https://github.com/tinygo-org/tinygo/issues/5350
- `supportsRecover` in TinyGo's `compiler/defer.go` at v0.42.0:
  https://github.com/tinygo-org/tinygo/blob/v0.42.0/compiler/defer.go
- `runtime.FuncForPC` in TinyGo's `src/runtime/stack.go`, v0.42.0 as
  installed by the devbox
- the TinyGo package of nixpkgs-unstable on 2026-09-28,
  `pkgs/by-name/ti/tinygo/package.nix`, version 0.42.0
- the documentation of `runtime.FuncForPC` in Go 1.27
- the client bundles in `live/assets`: the `transport` option of the socket
  in `phoenix.min.js`, and `putTitle` in `phoenix_live_view.min.js`
