export const meta = {
  name: 'assess-name-clash-coverage',
  description: 'Assess how solid alias-on-conflict detection of user names is, now and as livegen evolves',
  phases: [
    { title: 'Investigate', detail: 'seven dimensions, each with probe templates' },
    { title: 'Critique', detail: 'find gaps, spot-check probes' },
  ],
}

const S = '/private/tmp/claude-501/-Users-bilus-dev-bilus-live-templ/28c8de19-10ba-4013-989e-13a5f8834a79/scratchpad'
const BT = '`'

const COMMON = `
Context: live-templ2 at /Users/bilus/dev/bilus/live-templ2 is a Go library (LiveView-style server rendering for templ templates). Its code generator, livegen (package generator), reads a .templ file and writes <name>_templ.go (templ's own generator run on the transformed template AST) and <name>_live.go (livegen's emitters). The repo is literate: book/*.org and book/implementation/*.org tangle into the Go files, but read the Go files directly.

STRICT RULES:
- Treat /Users/bilus/dev/bilus/live-templ2 as READ-ONLY: no edits, no make, no go generate, no git commands other than read-only ones (git log, git show, git grep, git diff). Do not touch /Users/bilus/dev/bilus/live-templ (a different project).
- Work only inside your scratch directory ${S}/assess/<KEY> (create it; KEY is given below).
- Probing recipe: for each probe create a directory under your scratch dir, copy ${S}/probe-loop/go.mod and ${S}/probe-loop/go.sum into it (module "fixture"; it replaces github.com/bilus/live-templ with the live-templ2 checkout), write state.go (package fixture) and p.templ (package fixture, import "github.com/bilus/live-templ/live"), then run '${S}/livegen-head .' (livegen at HEAD, which has no conflict handling) and 'go build ./...'. '${S}/livegen-new .' is the working tree's livegen, which rejects a template when a declaration hides a package from the generated code (see gosrc/hidden.go and generator/hidden.go in the repo); use it when you need to know whether that current check notices a case. Existing probes to copy from: ${S}/probe-tree, ${S}/probe-component, ${S}/probe-loop, ${S}/probe-block, ${S}/probe-cloop (each has state.go, p.templ, go.mod, go.sum).
- Report facts with evidence: probe directory, the template text, the command, and the relevant output lines, or file:line references. Mark anything you did not verify as unverified.

Background (#1655e): the generated code names packages (tree, component, form, live, templ) by their plain names. A template can declare a variable with such a name (a parameter, a loop variable, a variable of a {{ }} Go code block). That variable hides the package inside its scope, and the generated file fails to compile; e.g. a parameter named tree gives 'tree.New undefined (type *B has no field or method New)'.

Proposed fix: when livegen detects a conflict, it imports the conflicting package under an alias in the _live.go file and writes the alias in its own references to that package. The emitters (generator/live_qudy.go, generator/slots_qudy.go; qudy template lines start with //${BT}) write every package reference as literal text through qudyOut(format, args...) which calls g.generate; user text (template excerpts, the state parameter's name used as a receiver, replayed loop headers and keys) arrives through args. So a rewrite of package names inside the format strings changes exactly the generator's own references. Generated locals are meant to be gensyms (name_qdN), so in theory only names declared by the user can clash.

Two candidate ways to find the user's names:
- Strategy G: parse the generated _live.go with go/parser and collect every declaration site (function and method parameters, receivers, results, := and var/const declarations, range variables, function literal parameters, labels, type switch variables, and so on). A declared name equal to the name of a package that the generated code references means a conflict, and the package gets an alias.
- Strategy T: collect names from the templ AST before generation: the live templates' parameters, loop variables (gosrc.ParseFor), top-level names of {{ }} code blocks (gosrc.DeclaredNames).
The maintainer asks: how likely is each to miss a name now, and as the code evolves?
`

const FINDINGS = {
  type: 'object',
  properties: {
    summary: { type: 'string' },
    findings: {
      type: 'array',
      items: {
        type: 'object',
        properties: {
          title: { type: 'string' },
          category: { type: 'string', enum: ['decl-site', 'fixed-name', 'ref-source', 'package-block', 'imports', 'evolution', 'prototype', 'other'] },
          detail: { type: 'string' },
          evidence: { type: 'string' },
          buildBreaksToday: { type: 'string', enum: ['yes', 'no', 'unknown', 'n/a'] },
          strategyG: { type: 'string', enum: ['covered', 'missed', 'n/a'] },
          strategyT: { type: 'string', enum: ['covered', 'missed', 'n/a'] },
          aliasingFixes: { type: 'string', enum: ['yes', 'no', 'partly', 'n/a'] },
        },
        required: ['title', 'category', 'detail', 'evidence', 'buildBreaksToday', 'strategyG', 'strategyT', 'aliasingFixes'],
      },
    },
  },
  required: ['summary', 'findings'],
}

const DIMENSIONS = [
  {
    key: 'decl-sites',
    prompt: `KEY=decl-sites. Enumerate every construct through which a user-chosen name becomes a Go declaration in the generated _live.go or _templ.go, for templates that livegen accepts today. Read generator/templ.go (markup parsing: which templ nodes live templates support and which livegen rejects), generator/loop_slot.go, generator/live.go (rowCase, rowLoop), generator/live_qudy.go, generator/slots*.go, generator/components.go, transform/*.go, and the templ parser node types livegen handles (for, if, switch, GoCode, template calls, children). Candidate sites: live template parameters (tree function); the state parameter reused as the receiver of DispatchTable and DispatchTarget, possibly taken from a template in another .templ file of the same package (see liveGroup); loop variables of range loops (keyed, plain, stream, nested); three-clause for loops if accepted; replayed loop variables in DispatchTarget; {{ }} code block declarations (:=, var, const, type, function literal parameters, labels, declarations in nested blocks inside a code block); if/else and switch in templates (accepted in live templates today? their init statements); templ calls with children; plain templates called from live templates; anything else you find. For EACH site: (1) is it accepted today, (2) does the name appear as a declaration in the generated _live.go (Strategy G sees it) and/or in _templ.go, (3) does Strategy T see it, (4) probe it with the name tree (and component or live where relevant) using livegen-head + go build: does the build break, and in which file. One finding per site.`,
  },
  {
    key: 'fixed-names',
    prompt: `KEY=fixed-names. The design assumes that every variable the generator declares is a gensym. Check that claim. List every identifier the emitters write in a declaration or as a reference that is neither a gensym (qudyGensym, or name# in a qudy template) nor copied from the user: for example the lv parameter of dispatch entry closures, the id parameter of DispatchTarget, err, fixed method and function names (DispatchTable, DispatchTarget, <name>Tree), the guard livegen_<file>, anything in generator/*_qudy.go, generator/live.go, generator/components.go, generator/bindings.go, generator/templ.go. For each fixed name, construct a template whose user-declared name clashes with it and probe with livegen-head + go build, e.g. 'templ p(ctx live.Ctx, lv *B)' with a click handler; 'templ p(lv live.Ctx, id *B)' with a nested component, so a DispatchTarget is generated; a loop variable or code block variable named like a fixed local; a template named like a generated function. Then read the git history of the emitters (git log --oneline -- generator/live_qudy.go generator/slots_qudy.go generator/live.go generator/components.go; git log -p for commits whose message mentions shadow, gensym, keys, component, unused, name, clash) and the entries of todo.org marked BUG about names, to find past bugs where a fixed generated name clashed with a user name (e.g. 'a loop variable named keys or component breaks the generated DispatchTarget'). Report each fixed name with its probe result, and each historical bug with its commit or plan entry.`,
  },
  {
    key: 'ref-sources',
    prompt: `KEY=ref-sources. Enumerate every source of package-qualified references (pkg.X) that end up in the generated _live.go and _templ.go, and decide for each whether aliasing through the emitters' format strings would cover it. Sources to check: (1) emitter literal text in generator/live_qudy.go and generator/slots_qudy.go (list each package and its members); (2) Go code in the generator that builds output text with package names outside qudy literals; (3) transforms in transform/*.go that write package references into the templ AST (the keys transform writes live.RowID, the sugar transform writes live.On; find all of them, live.For and anything else), which then appear inside template excerpts in _live.go and in templ's _templ.go; (4) templ's own generator output in _templ.go (templ.X references, templ_7745c5c3_ locals); (5) user text copied into generated code. For (3) and (4), probe with livegen-head + go build: a template with {{ live := 1 }} or a loop variable named live, followed by a sugar click handler (phx-click={ b.Inc }, without live.On) and by a keyed loop with a nested component; a template parameter named templ. Report which file breaks and the compiler message. For each source state whether a change in the _live.go emitters alone can cover it, and what else a fix would need (e.g. an aliased import added to the template file's AST before templ generates _templ.go).`,
  },
  {
    key: 'package-block',
    prompt: `KEY=package-block. Go forbids declaring a name in both the file block (an import) and the package block. Check conflicts between the imports of the generated _live.go (tree, component, form, live, templ) and package-level names: template names (templ generates a package-level func per template, so 'templ form(...)' declares func form); the generated package-level names (<name>Tree functions, livegen_<file> guards, methods); the user's package-level declarations in other .go files of the package (type form struct{...}, var tree = ..., func component() ...). Probe with livegen-head + go build: e.g. 'templ tree(lv live.Ctx, b *B)'; 'templ form(lv live.Ctx, s *S)' on a page with a form handler (see e2e/support/signup.templ and generator/testdata/forms for form handlers); 'type component struct{...}' in state.go with a keyed loop and a nested component, so component.RowKeys is generated. Record the compiler messages. Then read gosrc (gosrc/gosrc.go: Parse, Package) and how generator/generator.go and the dispatch inliner scan the package and its .templ files, to find whether livegen already knows every package-level name (types, funcs, vars, consts of every .go file; template names of every .templ file). State whether Strategy G, which parses the generated _live.go alone, sees these conflicts, and what it would need.`,
  },
  {
    key: 'imports',
    prompt: `KEY=imports. usedImports in generator/live.go picks the imports of _live.go by a regex (\\bname\\.) over the generated body, and always imports tree. Find the cases where a user-declared name equal to an import's name leads to a wrong import set: a package imported but unused ('imported and not used'), or needed but missing. Probe with livegen-head + go build: (a) the template imports net/url and uses url.QueryEscape in one expression, and a keyed loop's variable is named url and read as url.ID elsewhere; (b) a state parameter named component on a page without row loops but with a click handler, so the DispatchTable writes component.Inc(lv); (c) a state parameter named templ, and one named form; (d) any other case you find. Then reason about the aliasing fix: after livegen aliases package P, when must the plain import of P stay (user text that means the package, such as live.Ctx in the copied parameter list or live.On in excerpts) and when must it go (only the user's own variable named P remains)? Can the regex decide that, or does it need go/parser's resolution of the generated body? Report findings with probe evidence.`,
  },
  {
    key: 'evolution',
    prompt: `KEY=evolution. Assess how the risk of missing a user name, or a package reference, changes as the code evolves. Read todo.org (the '* Next steps' section and the entries it references: #610ba warnings on the page, #12a91 forms stage 1, #a5c23 JavaScript hooks, #637d4 children in a live template, #db267 conditionals in templates; resolve an id with 'python3 tools/plan.py --find <id>' run from the repo root, which only reads), notes/better-streams.md, LOG.org, and the git history (git log --oneline; git log --stat -- generator/ transform/; git log -p on generator/*_qudy.go and transform/*.go where relevant). Count, with commit hashes or plan entries as evidence: (a) changes that introduced a new place where a user name becomes a declaration in generated code; (b) changes that added a package reference in the emitters or a transform; (c) bugs from a fixed (non-gensym) generated name that clashed with a user name; (d) transforms that inject package references into template text. For each planned feature, predict the new declaration sites and package references it adds, and whether Strategy G or Strategy T would cover them without a code change. This is a reading task; probe only when a claim needs it.`,
  },
  {
    key: 'prototype',
    prompt: `KEY=prototype. Build a prototype of Strategy G in ${S}/assess/prototype as its own Go module (stdlib only): a program that parses a generated _live.go file and prints every declaration site whose name equals the name of one of the file's imports whose path starts with github.com/bilus/live-templ/ or equals github.com/a-h/templ. Write the collection twice: (1) a syntax walk over declaration sites (ast.FuncDecl Recv/Params/Results, ast.FuncLit params, ast.AssignStmt with token.DEFINE, ast.RangeStmt with token.DEFINE, ast.ValueSpec, ast.TypeSpec, ast.LabeledStmt, type switch assignments), without ast.Object; (2) through ident.Obj, the parser's resolution. Run both over the 14 generated fixture files /Users/bilus/dev/bilus/live-templ2/e2e/support/*_live.go (expect no conflict), and over probe outputs you generate with livegen-head that cover: a parameter named tree; a state parameter named component with a keyed loop and a nested component; a loop variable named tree; a loop variable named component in a keyed loop with a nested component (compiles today); a {{ }} code block variable named tree; a variable declared in a nested block inside a code block; a function literal parameter named tree inside an expression; a label. Report per case: detected by (1)? by (2)? does the build break without a fix (go build)? Also report the line count of each variant, and whether (1) misses any declaration kind that (2) finds.`,
  },
]

phase('Investigate')
const results = await parallel(DIMENSIONS.map(d => () =>
  agent(COMMON + '\n\n' + d.prompt, { label: `investigate:${d.key}`, phase: 'Investigate', schema: FINDINGS })
    .then(r => r && { key: d.key, ...r })
))
const done = results.filter(Boolean)
log(`${done.length}/${DIMENSIONS.length} investigations returned`)

phase('Critique')
const digest = done.map(r => `## ${r.key}\n${r.summary}\n` + r.findings.map(f =>
  `- [${f.category}] ${f.title} | breaks today: ${f.buildBreaksToday} | G: ${f.strategyG} | T: ${f.strategyT} | aliasing fixes: ${f.aliasingFixes}\n  ${f.detail}\n  evidence: ${f.evidence}`).join('\n')).join('\n\n')

const critic = await agent(COMMON + `\n\nKEY=critic. Below are the findings of ${done.length} investigations. Look for what they missed: a construct that declares a user name in generated code, a fixed generated name, a source of package references, a package-block conflict, an import-selection case, or an evolution risk that none of them covers. Probe each new candidate with livegen-head + go build, following the recipe. Also spot-check at least three findings that claim 'breaks today' or 'covered' by re-running or rebuilding their probes, and report any finding that does not hold. Return only new or corrected findings.\n\n` + digest,
  { label: 'critique', phase: 'Critique', schema: FINDINGS })

return { investigations: done, critic }
