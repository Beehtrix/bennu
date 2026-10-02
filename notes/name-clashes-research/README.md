# Research behind the note on name clashes

This directory holds the raw results of the research run of 2026-09-29. The
note `../name-clashes.md` draws its facts from them.

## The files

| File | Content |
|---|---|
| `findings.json` | every finding of the run, unchanged |
| `_experiments.tar.gz` | the probes: templates, generated files and build outputs |
| `workflow.js` | the workflow that ran the agents, with their prompts |

## The findings

`findings.json` has two keys. `investigations` lists seven investigations,
each with a `key`, a `summary` and its `findings`. `critic` holds the
critic's findings: new cases, and corrections to the others. Read the
critic's corrections first.

| Key | Question |
|---|---|
| `decl-sites` | where a user name becomes a declaration in the generated code |
| `fixed-names` | which generated names are not gensyms, and which user names clash with them |
| `ref-sources` | where the package references in the generated files come from |
| `package-block` | package-level names that clash with the imports of `_live.go` |
| `imports` | how `usedImports` picks imports, and what aliasing needs from it |
| `evolution` | the git history and the plans, as evidence of future risk |
| `prototype` | a prototype of the declaration walk over `_live.go` |

Each finding has a `buildBreaksToday` field and three verdicts: `strategyG`
for the parse of `_live.go`, `strategyT` for the walk of the template, and
`aliasingFixes`.

## The paths in the evidence

- A path into the repository names the lines of 2026-09-29.
- A path into the session's temporary directory contains
  `scratchpad/assess/`. The part after that prefix is the path inside
  `_experiments.tar.gz`. A path with `scratchpad/probe-` names a seed probe,
  kept under `seed/` in the archive.
- `livegen-head` is livegen built from commit 0cfc5de, without any check.
  `livegen-new` and `livegen-cur` are builds of the working tree with the
  rejection of #1655e. `livegen-new` predates the last change to the messages
  of `generator/hidden.go`, and its decisions match those of `livegen-cur`.

## The experiments

Unpack the archive outside the repository, since the Makefile runs
`go mod tidy` in every directory with a `go.mod`:

    mkdir -p /tmp/name-clashes
    tar -xzf _experiments.tar.gz -C /tmp/name-clashes

A probe directory has a `p.templ`, a `state.go` and a `go.mod`, which replaces
`github.com/bilus/live-templ` with the checkout at
`/Users/bilus/dev/bilus/live-templ2`. The `run.sh` script of an investigation
runs livegen and `go build` in a probe. The archive leaves out the binaries.
To build `livegen-head`, unpack commit 0cfc5de with
`git archive 0cfc5de | tar -x -C /tmp/head`, then run
`go build -o livegen-head ./cmd/livegen` in `/tmp/head`.
