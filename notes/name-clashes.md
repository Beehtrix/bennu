# Name clashes in generated code

Status: research of 2026-09-29, not planned. The maintainer decided on
2026-09-29 to leave the topic for now. The working tree keeps the rejection of
#1655e: livegen rejects a template when a declaration hides a package from the
generated code (`gosrc.HiddenImports` and `generator/hidden.go`).

The research ran eight agents over about 290 probe templates and read the git
history from 2026-09-01 to 2026-09-29. Section 10 lists the sources.

## 1. The problem

livegen writes Go code that refers to names by their plain spelling:

- packages: `tree`, `component`, `form`, `live` and `templ`, with 24 members
  in all
- fixed locals: `lv`, the parameter of each dispatch entry, and `id`, the
  parameter of `DispatchTarget`
- package-level names: `<template>Tree`, the methods `DispatchTable` and
  `DispatchTarget`, and the guard `livegen_<file>`

A template declares names too: parameters, loop variables, variables of Go
code blocks, and template names, which templ turns into package-level
functions. When a name of the user equals a name of livegen, the generated
code refers to the wrong thing. Most such cases fail to compile. A few compile
and misbehave.

## 2. The designs

- Rejection, in the working tree: livegen parses the finished `_live.go` and
  rejects a template when a package reference in the generated code resolves
  to a local declaration.
- Aliasing on conflict, the maintainer's direction: when livegen detects a
  conflict, it imports the package under an alias and writes the alias in its
  own references. The emitters write every package reference as literal text
  in qudy format strings, and user text arrives as arguments, so a rewrite of
  the format strings changes livegen's references alone.
- Unconditional aliasing, suggested by the research: the generated code always
  imports livegen's packages under reserved aliases, and no detection is
  needed for them.

## 3. Finding the user's names

The research compared two ways.

- Parse the generated `_live.go` and collect every declaration site:
  parameters, receivers, `:=`, `var`, `const`, `type`, range variables and
  function literal parameters. A prototype takes 94 lines as a syntax walk,
  and 20 lines through `ast.Ident.Obj`.
- Walk the template: the parameters of the live templates, the loop variables
  through `gosrc.ParseFor`, and the top-level names of code blocks through
  `gosrc.DeclaredNames`.

### Now

- The parse found every name declared in `_live.go` in the probes, including
  names that livegen copies from other `.templ` files. It also reports names
  without a possible clash: labels, variables of nested blocks and function
  literal parameters. For aliasing, such a report costs an alias without a
  use.
- The template walk misses two cases that break the build today. `DeclaredNames`
  skips a `type` declared in a code block. The inliner copies a nested
  component's state parameter from another `.templ` file into the page's
  `DispatchTable` as a local.
- The syntax walk misses no declaration that the `Obj` variant finds. The
  `Obj` variant misses receiver type parameters, and livegen writes none today,
  since it rejects generic state types.

### As the code evolves

- Seven commits between 2026-09-01 and 2026-09-27 added places where a user
  name becomes a declaration in `_live.go`: f9d03ac, bf5b714, 1edbbdc, 88af9e6,
  6031ca9, 3d4bce7 and 7d1796a. Three of them bring names from other templates
  or files. The parse needed no change for any of them. The template walk
  would have needed three changes.
- The planned conditionals (#db267) add the init statements of `if` and
  `switch`, and children (#637d4) move the caller's markup into new places.
  The parse covers both without a change. The template walk needs new
  readers.

## 4. What no search of `_live.go` finds

### Package-level names

Go rejects a name when an import declares it in the file block of `_live.go`
and a declaration repeats it in the package block. Each of these fails with
"tree already declared through import of package tree", or the same message
for another package:

- a template named `tree`, or `form` on a page with a form handler
- `type component struct{...}`, `var tree`, `func component()` or `const form`
  in a hand-written `.go` file
- a plain template, a `css` or `script` template, or top-level Go code in a
  sibling `.templ` file
- a declaration in a package-internal `_test.go` file, where `go test` and
  `go vet` fail and `go build` passes
- a declaration in a build-constrained file, where only the matching build
  fails

livegen does not know these names today. `gosrc.Parse` keeps the non-generic
types and the methods of non-test files, and `templsrc.Load` keeps live
templates alone. A detection needs a scan of the whole package, and every
`_live.go` then depends on every file of the package: an edit elsewhere can
leave a stale `_live.go` until the next run of livegen. An alias fixes each of
these cases, except a package-level `live` or `templ`, since the template's
own `_templ.go` needs those names unaliased.

### References from the transforms

The sugar transform writes `live.On` and `live.RowID`, and the keys transform
writes `live.NewKeys()`. This text reaches `_live.go` inside template excerpts
and `_templ.go` through templ's generator, so an alias in the emitters does
not reach it. A loop variable or a code block variable named `live`, followed
by a sugar event or a keyed loop, fails in both files. A fix needs four
parts: the transforms write the alias, an aliased import joins the template
file's AST before templ runs, `rowIDOf` accepts the alias, and livegen decides
before the transforms run. A parse of `_live.go` comes too late for that
decision. A hand-aliased probe builds (`ref-sources/s04-sim-alias-transforms`).

Planned additions to this text: `live.For` from the forms sugar, an inserted
`phx-change`, and possibly `form.Value` and `form.Checked`.

### templ's own file

templ's generated code names `templ` and `templruntime`, and declares `ctx` in
every template body. A name `templ` breaks `_templ.go` under stock templ as
well. No change in `_live.go` fixes that, so livegen can only reject such a
name.

## 5. Fixed names in the generated code

The rule that generated locals are gensyms has exceptions. qudy copies a plain
identifier of an output line as written, so each new emitter can add one.

| Name | Written by | A clash |
|---|---|---|
| `lv` | each dispatch entry closure, since 343cc78 | `templ p(ctx live.Ctx, lv *B)` with a handler fails with `lv.Inc undefined` |
| `id` | `DispatchTarget`, since 1edbbdc | A parameter `id` in `lv.WithID(id)` builds, and `DispatchTarget` never finds the child. A state parameter `id` fails with `id redeclared`. |
| `<template>Tree` | the tree function | A template or a Go function with that name. A local with that name hides the callee's tree function. |
| `DispatchTable`, `DispatchTarget` | methods on the state type | a field or a method with that name on the state type |
| `livegen_<file>` | the guard | A user variable with that name. Two file names with one guard. |
| `_key<line>_<col>`, `_keys<line>_<col>` | the keys transform | a user variable with that name |
| `t_qd1` and other gensyms | qudy | the suffix `_qdN` is not reserved, so a parameter `t_qd1` breaks the tree function |
| `string`, `any`, `len`, `true`, `nil`, `error` | the emitters | A user declaration of a predeclared name. A package-level `len` compiles and breaks row routing. |

Two such clashes were fixed before. The tree local `t`, later `livegenTree`,
became a gensym in 08bb9a0 on 2026-09-02. The replay's fixed `keys` and its
`component.MatchKey` inside the loops came with 7d1796a on 2026-09-27 and left
with 0cfc5de on 2026-09-29. `keys` arrived 25 days after gensyms became the
rule, and the tests passed, since a clash needs one particular user name.

The research suggested a guard test, not built: run the declaration walk over
every generated file of the tests, and require each declaration outside the
template excerpts to be a gensym or a name copied from a template. Today it
would flag `lv` and `id`, and it would have flagged `keys` and `livegenTree`.

## 6. Import selection

`usedImports` picks the imports of `_live.go` with the regular expression
`\bname\.` over the generated body, and it always imports `tree`. It cannot
tell a package from a user variable with the package's name, and it gives a
wrong import set today in cases like these:

- A loop variable `url` in a file whose live templates do not use `net/url`
  fails with "imported and not used".
- A loop variable `component` in a row without a live call, or a state
  parameter `component` on a page without rows, gets an unused `component`
  import.
- `_live.go` drops the alias of a template import.
- User text copied from another `.templ` file, such as a replayed key, can
  name a package without an import in this file.

Aliasing needs the decision from Go's resolution instead. After the rewrite,
the plain import of a package stays when the package name of some selector
stays unresolved (`Ident.Obj == nil`), and the alias stays when the body uses
it. `live` needs both in a common case. The parameter list copies
`lv live.Ctx`, and Go resolves parameter types outside the function, so the
plain `live` names the package even beside a parameter named `live`. Go
accepts two imports of one path under two names.

## 7. The rejection in the working tree

The check of #1655e flags a selector in the generated code whose package name
resolves to a local. On the probes, it accepted templates that fail to build:
package-level names, a user import named like a package of livegen, the
unused imports of section 6, and the references from the transforms. It also
rejects a template that builds: a loop variable named `component` and read by
a replayed key, since the replay copies the key without a line directive.

## 8. What an implementation needs

Either aliasing design needs these parts:

- The emitters' package references get the alias in the format strings, and
  `generateHeader` writes the aliased import. Text built with `qudyCapture`
  reaches `g.generate` as an argument, so the rewrite has to cover it too.
- The transforms write the alias, an aliased import joins the template file's
  AST, and `rowIDOf` accepts the alias.
- Import selection goes through resolution, as in section 6.
- `lv` and `id` become gensyms, and the guard test of section 5 keeps new
  fixed names out.
- livegen rejects the name `templ`, since only templ's generator can change
  its own references.

Aliasing on conflict adds three more parts: the parse of `_live.go`, a scan of
the whole package, and a second pass for the transforms. Unconditional
aliasing needs none of them, and it changes every generated file and every
listing of generated code in the book.

## 9. Other bugs the research found

These do not involve packages. `todo.org` records each with a reproduction:

- the fixed names `lv` and `id` of section 5
- import selection by text, as in section 6
- A code block that redeclares a parameter, as in
  `{{ title := strings.ToUpper(title) }}`, compiles in `_templ.go` and fails in
  `_live.go`, since templ puts the body one block deeper.
- A row's code block `{{ b := it }}` hides the state parameter, and the page
  renders an event name missing from the dispatch table.
- `ctx` means templ's context in the dead render and a package-level `ctx` in
  the live tree.

Not in `todo.org`: user text that livegen moves into `DispatchTarget` binds to
other names there. The receiver takes the state name of the group's first
template. A replayed range may read a parameter or a code block variable
absent from the replay, and with a parameter named `id` the row is lost. A
replayed key resolves its package names against the imports of the owner's
file.

## 10. Sources

`name-clashes-research/` holds the raw results:

- `findings.json`: 138 findings of seven investigations and a critic, each
  with its evidence
- `_experiments.tar.gz`: the probe templates, their generated files and the
  build outputs
- `workflow.js`: the workflow of the run, with the agents' prompts

Its `README.md` explains the paths in the evidence.
