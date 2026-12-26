# Tasks

## 1. Remove the reload machinery

- [x] 1.1 Delete `internal/secretreload`, `reload.go`, `reload_test.go`, `internal/provider/reloadable.go` and its test. Create the provider and the login directly in `main.go`. Verify with `mise run test` and that `TestServerPassesSettings` still passes.
- [x] 1.2 Remove `SecretReloadInterval`, `DefaultSecretReloadInterval`, `Config.SecretFiles` and `config.SecretFiles` from `internal/config`, keeping the startup check of `<NAME>_FILE` files. Verify with config tests: file variants are still read and checked, and `SECRET_RELOAD_INTERVAL` no longer fails startup with any value.
- [x] 1.3 Remove `Credentials` from `auth.Config` and `server.Config`, and the swapping from `auth.Credentials` (no atomic pointer or `Set`), keeping the constant-time comparison. Verify with the auth tests minus the two replacement tests.

## 2. Documentation

- [x] 2.1 Replace "Reloading rotated secrets" in `docs/secrets.md` with a short "Rotating secrets" section (restart; `kubectl rollout restart` or Reloader). Remove `SECRET_RELOAD_INTERVAL` from `docs/settings.md` and the reload rows from `docs/troubleshooting.md`. Add a `Removed` entry marked **Breaking:** to `CHANGELOG.md`. Verify that `grep -rni 'reload' docs/` finds only the systemd `daemon-reload` and the new section, and that docs links to `secrets.md#reloading-rotated-secrets` are gone.

## 3. Verification

- [x] 3.1 Run `mise run fmt:check`, `mise run test`, `mise run test:race`, `mise exec -- go vet ./...`, `mise exec -- go vet -tags live ./...`, `mise run vuln` and `openspec validate remove-secret-reload --strict`. Verify all pass.

## Workflow follow-up

- Archive the change, which deletes `openspec/specs/secret-reload`.
