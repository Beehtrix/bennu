# Review of the CachedStream prototype against the decisions and the rules

Reviewer: review-rules. Date: 2026-09-29. Port of my fixture server: 4101.

My copy of the prototype: `/private/tmp/claude-501/-Users-bilus-dev-bilus-live-templ/28c8de19-10ba-4013-989e-13a5f8834a79/scratchpad/wf3/review-rules/repo`
(called REPO below). All paths with line numbers are paths in REPO unless
the text says otherwise.

Status of this file: in progress. Sections are added as the review proceeds.

## 0. Sources read

- `notes/better-streams.md` (the spec, sections 3, 4, 5 and 9).
- `notes/better-streams-research/README.md`.
- `notes/better-streams-prototype.patch`.
- `AGENTS.md` of the repository, and `~/.claude/go-rules.md`.
- `stream/cached_stream.go`, `stream/stream.go` of the prototype.

(more below as the review proceeds)

## 1. Setup and the state of the prototype in my copy

- `go build ./...` passes; `go test ./stream ./transform ./component ./e2e/support` and `go test -short ./generator` pass (run in REPO on 2026-09-29).
- The patch `notes/better-streams-prototype.patch` leaves out four files that differ between REPO and the maintainer's tree: `transform/keys_cached_test.go` (new), `transform/keys_test.go` (line 19 passes `packageOf(t, c.State)` instead of `gosrc.Package{}`), `generator/testdata/testcases/loops.yaml` (five new test cases) and `transform/testdata/testcases/keys.yaml` (one new test case). The "clean" copy `repo-orig` has the two transform test files as well, so `diff -ruN` did not list them.
- REPO also holds `zz/` with four experiments of the prototype's author (single, shared, novalue, nested), outside the patch.
- Port of my fixture server: 4101, set in `e2e/support/main.go:34-35` and `e2e/playwright.config.js:5,9`.

## 2. Facts read in the sources

### 2.1 Phoenix 1.2.8, `lib/phoenix_live_view/live_stream.ex` (fetched from raw.githubusercontent.com, saved as `wf3/review-rules/phoenix/live_stream.ex`)

- `insert_item` prepends `{item_id, at, item, limit, update_only}` to `inserts` (lines 67-71). `annotate_comprehension` writes the inserts in that stored order (lines 79-90), so the wire lists the latest insert first. livetempl's `Batch.Stream()` (REPO `stream/stream.go:130-138`) reverses its entries for the same order.
- `reset` sets `reset?: true` and keeps the inserts pending before it (lines 51-53). `Stream.Reset` (REPO `stream/stream.go:91-96`) does the same, and both CachedStreams inherit it.
- At the render, `uniq_inserts` keeps the most recent insert per id (lines 101-104, 124-130), and the wire keeps every insert, duplicates included. livetempl: `rows()` yields the latest entry per id (`stream/stream.go:141-153`), `Batch.Stream()` writes every entry.

### 2.2 The client, `e2e/node_modules/phoenix_live_view/priv/static/phoenix_live_view.esm.js` (version 1.2.8 by `package.json`)

- Lines 2669-2672: `streamInserts[key]` is overwritten per insert in wire order, so the LAST insert on the wire (the EARLIEST call on the server) decides `streamAt`, `limit` and `updateOnly` of a row with two inserts in one patch.
- Lines 2673-2683: a reset removes every row of the ref, a delete removes the row by id, both through `removeStreamChildElement`.
- Lines 2794-2807: `removeStreamChildElement` keeps the element in `streamComponentRestore` when the same patch has an insert for its id (update-only included), else removes it.
- Lines 2499-2509: `onBeforeNodeAdded` drops an update-only insert without a restored element, and adds the restored element for a row the same patch removed. So: update-only insert + delete of one id in one patch = the row stays and moves to the insert's position; update-only insert alone for a row not on the page = nothing.

### 2.3 livetempl dispatch, REPO `live/event.go`

- `dispatchNested` (lines 252-277) calls `DispatchTarget` once per id segment (line 254 via `target`), then runs the handler entry. A missing handler is an error (line 274), and `interpreter.event` turns any error into a crash of the page process (`interpreter/interpreter.go:142-163`).
- One event runs one handler and one render (`interpreter/interpreter.go:145-156`). So two stream calls in one render come from one handler, or from mount.
