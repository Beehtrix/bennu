export DFD_ARGS := --theme plex --background ffffff

CHECK_EXTRA = -x .lit -x .ci -x .github -x .dockerignore -x Dockerfile -x ARD.org -x todo.org -x ROADMAP.org -x NEW_PROCESS.md -x REVIEW.md -x .projectile -x .claude -x .devbox -x .envrc -x .venv -x devbox.json -x devbox.lock -x node_modules -x package.json -x package-lock.json -x test-results -x diagrams -x assets -x '*_templ.go'
# A checkout has no lit/: the toolchain is vendored, not committed. Make
# remakes a missing include and restarts, so any target bootstraps it.
lit/lit.mk:
	go run github.com/bilus/babble@latest vendor

include lit/lit.mk

before_tangle::
	@echo "Running before_tangle hook"

# templ runs before tidy: the code it generates carries imports that
# tidy must see, and *_templ.go is generated rather than committed.
after_tangle::
	@if [ -d . ]; then \
		set -e; \
		for d in $$(find . \( -name .claude -o -name node_modules \) -prune -o -name go.mod -exec dirname {} \; | sort); do \
			if [ -n "$$(find "$$d" -name '*.templ' -print -quit)" ]; then \
				echo "templ generate: $$d"; \
				( cd "$$d" && templ generate ); \
			fi; \
			echo "go mod tidy: $$d"; \
			( cd "$$d" && go mod tidy ); \
		done; \
	fi

.PHONY: generate test
generate:
	templ generate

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
