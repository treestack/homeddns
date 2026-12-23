# Tasks

## 1. History

- [x] 1.1 Add `internal/status.Store` (per-hostname entries, 256 limit, injectable clock); verify with unit tests for good, nochg, 911 and eviction
- [x] 1.2 Record results in `update.Service.Apply` when `Status` is set; verify with tests that rejected requests are not recorded

## 2. Page

- [x] 2.1 Serve `GET /status` behind Basic auth with an embedded `html/template` page and security headers; verify with server tests for content, empty state, 401, 405 and headers
- [x] 2.2 Wire the store in `main.go`; document the page in the README

## 3. Verification

- [ ] 3.1 Run `mise run fmt:check`, `go vet ./...`, `mise run test`, `mise run test:race` and `openspec validate add-status-dashboard --strict`; verify all pass
