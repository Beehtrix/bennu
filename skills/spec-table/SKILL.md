---
name: spec-table
description: Use when reviewing or editing the test rows of bennu, the YAML files under testdata/testcases, when the user asks to see a spec table, the test rows or the sugar rows as HTML, and before marking a row in a spec file, such as sugar2.
---

# Spec tables as HTML

## Overview

Every table-driven test of bennu reads its rows from a YAML file under a
package's `testdata/testcases/`, through `testcases.Read` in
`internal/testcases`. A file is a list of rows, and a row is a mapping.
`go run ./skills/spec-table` serves every such file as an HTML page: a
section per row, a diff where a column is a rewrite of another, and a
search box with column filters. The server reads the files on every
request, so an edit shows on refresh.

## Running it

From the repository root:

```bash
go run ./skills/spec-table
```

The index at http://127.0.0.1:4011/ lists the files by package. `-port N`
picks another port, and `-root DIR` another checkout. In the Claude desktop
app, `preview_start` with the name `specs` runs it from
`.claude/launch.json`.

Claude Code loads the skill through `.claude/skills/spec-table`, a symlink
to this directory. `.claude/` is gitignored, so a fresh checkout adds it:

```bash
ln -s ../../skills/spec-table .claude/skills/spec-table
```

## What the page shows

| Element | Meaning |
|---|---|
| `#12 a handler gains lv`, `sugar.yaml:140` | the row's position in the file and the line of its mapping, for edits |
| `want` as a diff | the lines of `want` against `template`: red lines are removed, green lines added, and a line that only changed its indentation stays plain |
| `want2`, `expectedError2` as a diff | against `want` and `expectedError`: what sugar2 expects differently, empty when it agrees |
| `sugar2 39/58` in the header | the rows marked for the sketch. Its harness runs those and skips the rest |
| Full expected | shows the column as written instead of the diff |

The search box matches text anywhere in a row. A term `column:value`
matches a short column exactly: `sugar2:yes` keeps the marked rows, and
`sugar2:` the unmarked ones.

## Conventions

- The YAML files were tangled from the book, and their first line still
  says so. Since 2026-11-07 they are edited directly, and the test that
  reads a file is the reference for a column's meaning.
- `testcases.Read` lowercases the keys, so a column matches a struct field
  by name, case aside. A new column needs a field in the test's row struct,
  or the test ignores it.
- `want2` and `expectedError2` replace `want` and `expectedError` for
  sugar2 alone, and only when they are not empty.
- A row's name is its subtest's name, with spaces as underscores, so
  `go test ./internal/_sugar2 -run 'TestSugar/a_handler_gains_lv'` runs a
  row alone.

## Common mistakes

| Mistake | Fix |
|---|---|
| Running the server in the foreground of a tool call | `preview_start` with the name `specs`, or a background command |
| Editing a row in the book | Edit the YAML file. The book is no longer maintained |
| `sugar2: yes` with another case or extra spaces | The harness compares the value with `yes` exactly |
| A new column without a struct field | Add the field to the row struct of the test |
