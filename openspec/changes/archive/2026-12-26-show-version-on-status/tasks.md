# Tasks

## 1. Version on the status page

- [x] 1.1 Add `Version` to `server.Config`, pass it from `main.go` through `statusHandler` into the status view, and show it in the footer of `status.html` (omitted when empty). Verify with `TestStatusPageShowsVersion` and that `/health` still answers `OK` alone.
- [x] 1.2 Mention the version in the Status page section of `docs/api.md` and add an `Added` entry to `CHANGELOG.md`. Verify the wording matches the spec.

## 2. Verification

- [x] 2.1 Run `mise run fmt:check`, `mise run test`, `mise exec -- go vet ./...` and `openspec validate show-version-on-status --strict`. Verify all pass.

## Workflow follow-up

- Archive the change and open a pull request after the maintainer's OK.
