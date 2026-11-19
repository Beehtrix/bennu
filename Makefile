export DFD_ARGS := --theme plex --background ffffff

CHECK_EXTRA = -x .lit -x .ci -x .github -x .dockerignore -x Dockerfile -x todo.org -x ROADMAP.org -x DEPRECATED_PROCESS.md -x REVIEW.md -x LOG.org -x tools -x .projectile -x .dir-locals.el -x .claude -x .devbox -x .envrc -x .venv -x devbox.json -x devbox.lock -x node_modules -x package.json -x package-lock.json -x test-results -x diagrams -x assets -x '*_templ.go' -x '*_live.go' -x '*_gen.go' -x qudy_runtime.go -x bench.txt
# A checkout has no lit/: the toolchain is vendored, not committed. Make
# remakes a missing include and restarts, so any target bootstraps it.
lit/lit.mk:
	go run github.com/bilus/babble@latest vendor

include lit/lit.mk

before_tangle::
	@echo "Running before_tangle hook"

# The bennu CLI walks the tree for every template, and runs before tidy: the
# files it writes carry imports tidy must see, and *_templ.go and
# *_live.go are generated rather than tangled. The tangle leaves go.mod
# without requires, so go run adds them back first.
after_tangle::
	GOFLAGS='$(GOFLAGS) -mod=mod' go run ./cmd/bennu .
	@git ls-files -- go.mod '*/go.mod' | while IFS= read -r f; do \
		d=$$(dirname "$$f"); \
		echo "go mod tidy: $$d"; \
		( cd "$$d" && go mod tidy ); \
	done

.PHONY: generate test
generate:
	GOFLAGS='$(GOFLAGS) -mod=mod' go run ./cmd/bennu .
	GOFLAGS='$(GOFLAGS) -mod=mod' go run ./internal/generator2/cmd/generator2 $$(grep -v '^#' internal/generator2/files.txt)

# test runs the examples' tests too: each example is a module of its own,
# which go test ./... leaves out. A directory that starts with _ holds a
# sketch outside the book, with no generated files in the tree.
test: generate
	go test ./...
	@for d in examples/[!_]*/; do echo "go test: $$d"; ( cd "$$d" && go test ./... ) || exit 1; done
	cd e2e && npx playwright test

# bench compares the dashboard's benchmarks with the baseline in
# examples/dashboard/testdata/bench.txt, which bench-baseline records. Run
# both on one machine: a baseline from another machine compares nothing.
BENCHSTAT = go run golang.org/x/perf/cmd/benchstat@v0.0.0-20260929162123-406019bb8b68
BENCH = go test -run '^$$' -bench . -count 10

.PHONY: bench bench-baseline
bench:
	@out=$$(mktemp); cd examples/dashboard && $(BENCH) > $$out && $(BENCHSTAT) baseline=testdata/bench.txt now=$$out; rm -f $$out

bench-baseline:
	cd examples/dashboard && $(BENCH) > testdata/bench.txt

# lit.mk's setup bootstraps a fresh template and refuses once BOOK.org
# exists; shadow it only when invoked so the override warning stays
# out of every other make run.
ifneq (,$(filter setup,$(MAKECMDGOALS)))
setup:
	cd e2e && npm ci && npx playwright install chromium
endif

DEPGRAPH ?= go run github.com/bilus/Scratchpad/go-depgraph/cmd/depgraph@latest
DIAGRAM = book/diagrams/packages.svg
LAYERS = $(wildcard book/diagrams/layers.toml)

.PHONY: diagram
diagram: generate
	@mkdir -p $(dir $(DIAGRAM))
	$(DEPGRAPH) \
		-exclude 'e2e/...' \
		-exclude 'internal/conformance' \
		-exclude 'internal/testcases' \
		-exclude 'internal/fixtures' \
		-exclude 'internal/gosrc/internal/methodcases/...' \
		-exclude 'internal/gosrc/internal/tones' \
		-exclude 'internal/formstruct/internal/fixture/...' \
		-exclude 'internal/safe' \
		-allow-peers \
		$(if $(LAYERS),-layers $(LAYERS),) -o $(DIAGRAM) .
	open $(DIAGRAM)
