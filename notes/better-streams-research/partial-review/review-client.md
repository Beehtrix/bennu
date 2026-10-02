# Review of the CachedStream prototype against the real client

Reviewer: review-client. Port: 4103. Date: 2026-09-29.

Copy under review:
`/private/tmp/claude-501/-Users-bilus-dev-bilus-live-templ/28c8de19-10ba-4013-989e-13a5f8834a79/scratchpad/wf3/review-client/repo`
(called `$R` below). It is a copy of the prototype `wf2/smallest-change/repo`.
The only change before the first run: the port 4114 became 4103 in
`e2e/support/main.go` and `e2e/playwright.config.js`.

Status of this file: work in progress. Sections are added as the work proceeds.

## 0. Setup

- Copied the prototype with rsync, linked `e2e/node_modules` to the
  maintainer's modules (read-only use).
- Client under test: `phoenix_live_view` 1.2.8, `phoenix` 1.8.9,
  `@playwright/test` 1.62.1 (`$R/e2e/package.json`).
