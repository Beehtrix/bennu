# Research behind the note on better streams

This directory holds the raw results of the research run of 2026-09-28. The
note `../better-streams.md` draws its facts and its measurements from them.

## The files

| File | Content |
|---|---|
| `findings.json` | every finding of the run, unchanged |
| `_experiments/` | the sources and the outputs of nine experiments |
| `partial-review/` | the partial review of the prototype, from 2026-09-29 |

The name `_experiments` starts with `_`, so the go tool ignores the Go files
inside it.

## The findings

`findings.json` has four lists.

| Key | Content |
|---|---|
| `readers` | 126 findings of four readers, each with its evidence |
| `confirmed` | the findings that three skeptics checked and kept |
| `refuted` | 18 findings that the skeptics corrected, each with the correction |
| `missing` | 36 points that no reader had reported |

Read `refuted` before `readers`. Most corrections concern a gap in livegen's
rejection that was closed during the run, so the readers' findings about that
gap are out of date.

## The paths in the evidence

The evidence names files by their paths at the time of the run. Three kinds
of paths occur.

- A path into the repository, with line numbers of 2026-09-28. The code has
  moved since.
- A path into the temporary directory of the session, ending in
  `scratchpad/wf/`. The part after that prefix is the path under
  `_experiments/`. Only nine experiments are kept here, so other such paths
  lead nowhere.
- A URL of the Phoenix source at the tag `v1.2.8`.

## The experiments kept

| Directory | What it shows |
|---|---|
| `client-exp` | the unmodified client against a scripted server: events, components, destroy messages |
| `skeptic-phx/exp` | the same experiments run again by a skeptic, with the client's answers to a wrong server |
| `skeptic/mem` | the memory of the last tree, and the time per event of a keyed loop and of a stream |
| `skeptic/browser` | a JS command, a form and a nested keyed loop in a stream row, in a browser |
| `skeptic/srv`, `skeptic/srv2` | nested rows losing their nodes, and two lists with one stream name |
| `skeptic/keytype` | a handler parameter of a named key type |
| `skeptic/errh` | a handler with an error result |
| `exp10` | a handler changing state without an insert, and the empty diff |

The generated `_templ.go` files, the binaries and the `node_modules`
directories are left out. `templ generate` and `npm install` bring them back.

## The partial review

A second run reviewed the prototype of `../better-streams-prototype.patch`
until the end of the usage credits. Three reviewers wrote reports, and the
other four agents never started.

| File | Content |
|---|---|
| `review-code.md` | the code review, with a table of 21 template shapes |
| `review_shapes_test.go.txt` | the Go test behind that table, renamed so the go tool ignores it |
| `review-code-shapes-output.txt` | the output of that test |
| `review-rules.md` | the review against the decisions, with facts from Phoenix's source |
| `review-client.md` | the setup of the client review |
| `review-client-scores-run.txt` | the prototype's ten browser specs, all passed |
| `review-client-all-run.txt` | the whole browser suite in the reviewer's copy |

The reports name their files by paths in the reviewers' copies of the
prototype, under the session's temporary directory.
