# Tasks

## 1. Settings lookup

- [x] 1.1 In `internal/config`, add the list of secret names and a file reader that trims trailing line breaks; verify with unit tests for newline, CRLF, kept inner and leading whitespace, missing and empty files
- [x] 1.2 Resolve `<NAME>_FILE` in `NewSettings` for the listed names only, from options and environment; verify with tests for direct value, file value, options-file key, `PORT_FILE` ignored, and a changed file read on the next lookup
- [x] 1.3 In `Load`, fail startup for both forms set, and for a missing, unreadable or empty file, naming setting and path; verify with tests, including that no file content appears in the error or at debug level

## 2. Credentials

- [x] 2.1 Verify the server credentials and each provider's credentials work from files: add `Load` tests with a fake registry for `AUTH_*`, and provider tests for netcup, Route53 (static keys and session token) and Cloudflare reading through `Settings`; verify `go test ./...` passes
- [x] 2.2 Check `RequireCredentials` and the commands that need no credentials (`update`, `version`, help) with file variants; verify with tests

## 3. Documentation

- [x] 3.1 Add `docs/secrets.md` (secret files; Docker and Kubernetes secrets; OpenBao/Vault Agent templates writing one file per secret; file permissions; a restart is needed after rotation until `reload-secret-files`) and add it to the toctree; verify `sphinx-build -W` succeeds
- [x] 3.2 Document the `_FILE` variants in `docs/settings.md` and the provider pages, and a Kubernetes volume example in `docs/installation.md`; verify the examples against the specs and the docs build

## 4. Verification

- [ ] 4.1 Run `mise run fmt:check`, `mise exec -- go vet ./...`, `mise run test`, `mise run test:race` and `openspec validate file-based-settings --strict`; verify all pass

## Workflow follow-up

- Archive the change after merge: sync the delta into `openspec/specs/secret-files` and move it to `openspec/changes/archive/`.
