export DFD_ARGS := --theme plex --background ffffff

CHECK_EXTRA = -x .lit -x .ci -x .github -x .dockerignore -x Dockerfile -x todo.org -x ROADMAP.org -x DEPRECATED_PROCESS.md -x REVIEW.md -x LOG.org -x tools -x .projectile -x .dir-locals.el -x .claude -x .devbox -x .envrc -x .venv -x devbox.json -x devbox.lock -x node_modules -x package.json -x package-lock.json -x test-results -x diagrams -x assets -x '*_templ.go' -x '*_live.go' -x '*_gen.go' -x qudy_runtime.go
# A checkout has no lit/: the toolchain is vendored, not committed. Make
# remakes a missing include and restarts, so any target bootstraps it.
lit/lit.mk:
	go run github.com/bilus/babble@latest vendor

include lit/lit.mk

before_tangle::
	@echo "Running before_tangle hook"

# livegen walks the tree for every template, and runs before tidy: the
# files it writes carry imports tidy must see, and *_templ.go and
# *_live.go are generated rather than tangled. The tangle leaves go.mod
# without requires, so go run adds them back first.
after_tangle::
	go run -mod=mod ./cmd/livegen .
	@for d in $$(find . \( -name .claude -o -name node_modules \) -prune -o -name go.mod -exec dirname {} \; | sort); do \
		echo "go mod tidy: $$d"; \
		( cd "$$d" && go mod tidy ); \
	done

.PHONY: generate test
generate:
	go run ./cmd/livegen .

test: generate
	go test ./...
	cd e2e && npx playwright test

# lit.mk's setup bootstraps a fresh template and refuses once BOOK.org
# exists; shadow it only when invoked so the override warning stays
# out of every other make run.
ifneq (,$(filter setup,$(MAKECMDGOALS)))
setup:
	cd e2e && npm ci && npx playwright install chromium
endif
