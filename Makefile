CHECK_EXTRA = -x .projectile -x .claude -x .devbox -x .envrc -x .venv -x devbox.json -x devbox.lock -x node_modules -x package.json -x package-lock.json -x test-results -x diagrams -x assets -x '*_templ.go'
include lit/lit.mk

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
