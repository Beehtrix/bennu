# Code review of the CachedStream prototype

Reviewer: review-code. Date: 2026-09-29. Port of my fixture server: 4102.

My copy of the prototype: `/private/tmp/claude-501/-Users-bilus-dev-bilus-live-templ/28c8de19-10ba-4013-989e-13a5f8834a79/scratchpad/wf3/review-code/repo`
(called `R` below). All paths and line numbers refer to that copy.

Status of this file: in progress. Sections are added as the review goes on.

## 0. What I read

- `notes/better-streams.md` (whole), `notes/better-streams-research/README.md`.
- `notes/better-streams-prototype.patch` (whole, 1449 lines).

- The prototype's Go sources in my copy: `stream/cached_stream.go`, `stream/stream.go`,
  `transform/keys.go`, `transform/sugar.go`, `transform/sugar_qudy.go`,
  `generator/components.go`, `generator/live.go`, `generator/live_qudy.go`,
  `generator/templ.go`, `generator/loop_slot.go`, `generator/slots_qudy.go`,
  `component/row.go`, `component/id.go`, `component/method.go`, `live/event.go`,
  `live/keys.go`, `interpreter/interpreter.go`, `tree/stream.go`, `tree/list.go`,
  `e2e/support/scores.go`, `scores.templ`, `scores_live.go`, `scores_test.go`,
  `scores_model_test.go`, `users_model_test.go`, `e2e/tests/scores.spec.js`.
- The client, `e2e/node_modules/phoenix_live_view/priv/static/phoenix_live_view.esm.js`
  (package.json says version 1.2.8): lines 2465-2525 (addChild, onBeforeNodeAdded),
  2668-2690 (the stream loop: inserts, reset, deletes), 2794-2806
  (removeStreamChildElement), 2873-2882 (maybeLimitStream).

## 1. Setup and baseline

Commands run in `R`:

    sed -i '' 's/4114/4102/g' e2e/support/main.go e2e/playwright.config.js
    go build ./...                       -> exit 0
    go vet ./stream ./transform ./generator ./component  -> exit 0
    go test ./stream ./transform ./component ./tree ./live  -> ok
    go test -short ./generator           -> ok (1.4 s)
    go test ./e2e/support                -> ok (0.85 s)
    go run ./cmd/livegen e2e/support     -> no difference to the prototype's files
    PATH=$HOME/go/bin:$PATH go generate ./generator ./transform
                                         -> live_qudy_gen.go, slots_qudy_gen.go,
                                            sugar_qudy_gen.go unchanged

So the prototype's generated files are reproducible from its sources.

### 1.1 The patch is incomplete

`diff -rq` between the prototype (`wf2/smallest-change/repo`) and the clean copy
(`wf2/smallest-change/repo-orig`) lists only the files of the patch. But a
`diff -rq` of the prototype against the maintainer's tree
(`/Users/bilus/dev/bilus/live-templ2`) shows more files that differ and are
NOT in the patch, because the "clean" copy already has them:

| File | Not in the patch | Content |
|---|---|---|
| `transform/keys_cached_test.go` | new file | 2 tests: the scan-based rejection for a cached stream, and `StreamExpr` with both markers |
| `transform/keys_test.go` | 1 line | `transform.Keys().Apply(tf, packageOf(t, c.State))` in the place of `gosrc.Package{}` |
| `transform/testdata/testcases/keys.yaml` | 25 lines | the test case "a cached stream loop" with the `/* cached stream */` marker |
| `generator/testdata/testcases/loops.yaml` | 98 lines | 5 test cases: batch, component in a cached row, the DispatchTarget lookup, a loop without a row variable, a keyed loop in a cached row |
| `e2e/support/scores_templ.go` | new file | templ's output, generated |
| `Makefile` | 1 line | `-x notes` dropped from CHECK_EXTRA (the maintainer's tree has it; unrelated) |

Evidence: the `diff` outputs are in section 1 of my shell log; the yaml
additions are quoted in appendix A. Whoever applies the patch to a fresh tree
gets a `generator` package whose tests do not cover the cached shapes, and a
`transform` test file that still passes a `gosrc.Package{}` (the scan-based
`streamType` then returns "" for every loop, so `TestKeysRejectsACachedStreamLoopOutsideAContainer`
would not exist to catch it).

## 2. livegen over the review's shapes

Test file: `R/generator/review_shapes_test.go` (21 cases, run with
`go test -short ./generator -run TestReviewShapes -v`; the full output is in
`../shapes-output.txt`). Each case writes a `state.go` and a `p.templ` into a
temporary directory and runs `generator.Generate`, like the project's own
`TestLoops`.

| Shape | livegen | Generated DispatchTarget / note |
|---|---|---|
| two components in one row, `&row.A` and `&row.B` | accepts | two row cases, `"Users.Items()"` and `"Users.Items()~2"`, each `t.Users.Resend(keys[0])` |
| a component in a keyed loop nested in the row | accepts | `len(keys) == 2`; `Resend(keys[0])` then `for _, tag := range row.Tags { MatchKey(keys[1], ...) }` |
| a CachedStream inside a nested component | accepts | `func (l *L) DispatchTarget` with `l.Users.Resend`; the page's has `case "List": return &t.List` |
| a CachedStream of a row type without a component | accepts | no DispatchTarget; the handler `t.Pick(id)` binds `live.Arg[string](id)` |
| a plain Stream beside a CachedStream | accepts | both `Consume`; `Resend` for the cached one only |
| a component in a plain Stream's row | rejects | "a stream row cannot hold a live component ... or keep the rows in a field of the type *stream.CachedStream" |
| a plain Stream nested in a cached row, component in the inner row | rejects | same message (the inner loop is a plain stream) |
| a cached stream loop outside a container | rejects | "a loop over a stream is the one child of an element with phx-update=\"stream\"" |
| a CachedStream reached through a loop variable, `g.Users` | rejects, MISLEADING | the same "keep the rows in a field of the type *stream.CachedStream" message, although the field is one. `streamType` (transform/keys.go:279-306) resolves only paths starting at the state parameter, so the loop gets the plain `/* stream */` marker |
| a CachedStream through a nested struct field, `t.Inner.Users` | accepts | `t.Inner.Users.Resend(keys[0])`, row name `"Inner.Users.Items()"` |
| a CachedStream field held by value | rejects | the message says `*stream.CachedStream`, which is right here |
| a CachedStream under an import alias, `*st.CachedStream[Row]` | rejects, MISLEADING | `streamType` compares the type's text with `"*stream."+name+"["` (transform/keys.go:300-302) |
| a component with the template's state, `&t.Shared`, in a cached row | accepts | `return &t.Shared, true`; see section 4.3 for the stale rows |
| the row itself as the component's state, `@child(lv, row)` | accepts | `return row, true` |
| a handler with the row's item as its receiver | rejects | "live.On(lv, row.Toggle): want a method of t, the state parameter" (as for a plain stream) |
| `break` in a cached row | rejects | "a stream row renders every pending insert" |
| an explicit id, `@child(lv.WithID("x"), &row.C)` | rejects | "a component call in a row gets its id from the row's key" |
| a component outside the row's element | rejects | "a stream row is one element" |
| the loop's id variable named `keys` | accepts, BROKEN OUTPUT | `if keys, row, ok_qd1 := t.Users.Resend(keys[0]); ok_qd1 { ... component.MatchKey(keys[1], ...)`: inside the block `keys` is the row id (a string), so `keys[1]` is a byte. Compile check in section 2.1 |
| a CachedStream nested in a cached row, `row.Notes` | rejects, MISLEADING | same cause as `g.Users`: the inner stream is not reached from the state parameter |
| two templates on one state type with different loop variable names | rejects | "the row id Users.Items() replays another loop in p": `sameReplay` compares the variable names (generator/live.go:412-414, 431-437). A keyed loop has the same limit through `lhs` |

