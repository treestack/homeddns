# Tasks

## 1. Setting

- [ ] 1.1 Parse `SECRET_RELOAD_INTERVAL` in `config.Load` (integer ≥ 0, default 10) and record which secret names use a `_FILE` variant; verify with tests for default, `0`, invalid value and the watched set

## 2. Reloading provider

- [ ] 2.1 Add the reloading `provider.Provider` wrapper with atomic swap, per-call counting and release of the retired provider after its last call; verify with race-enabled tests for swap during running calls, release exactly once, and `Close` during a swap
- [ ] 2.2 Document the wrapper's contract in its package comment; verify `go vet` passes

## 3. Authentication

- [ ] 3.1 Let `auth.Middleware` read its expected credentials from a replaceable source and keep the limiter untouched; verify with tests that old credentials get 401 and new ones pass after a replacement, and that a blocked client stays blocked

## 4. Watcher

- [ ] 4.1 Add the watcher in `internal/config` (or a new package): poll, compare content, settle over two polls, build the snapshot lookup, create the provider, apply provider and credentials together; verify with tests using a fake clock and fake registry for change, settle, multi-file rotation, symlink swap, and no change
- [ ] 4.2 Handle failures: missing, unreadable or empty file and provider creation error keep the old values, warn once per distinct failure and retry; verify with tests including recovery and that no secret value appears in any log line
- [ ] 4.3 Log applied reloads at info level with the changed setting names only; verify with a log-capturing test

## 5. Wiring

- [ ] 5.1 Start the watcher in `main.go` for `server` when there are watched files and the interval is above 0, and stop it before releasing the provider on shutdown; verify with a test for the shutdown order and for a change pending at SIGTERM
- [ ] 5.2 Add an end-to-end test: server with a fake provider and file-based credentials, rotate files, verify updates use the new provider and login uses the new password; verify `mise run test:race` passes

## 6. Documentation

- [ ] 6.1 Update `docs/secrets.md`: reloading with OpenBao/Vault Agent including dynamic credentials, the settle delay, what is and is not reloaded, how bad files behave; verify `sphinx-build -W` succeeds
- [ ] 6.2 Add `SECRET_RELOAD_INTERVAL` to `docs/settings.md` and a troubleshooting row for "reload warnings in the log" and for `911` after a rotation; verify against the spec and the docs build

## 7. Verification

- [ ] 7.1 Run `mise run fmt:check`, `mise exec -- go vet ./...`, `mise run test`, `mise run test:race` and `openspec validate reload-secret-files --strict`; verify all pass

## Workflow follow-up

- Implement after `file-based-settings` is merged and archived.
- Archive the change after merge: sync the delta into `openspec/specs/secret-reload` and move it to `openspec/changes/archive/`.
