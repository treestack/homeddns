# Tasks

## 1. Remove the cleanup

- [x] 1.1 Remove `CleanupStaleRecord` and `cleanup`/`otherType` from `internal/update`, the setting from `internal/config` (including its log line) and `main.go`, and the cleanup tests (`TestCleanup`, `TestCleanupConcurrentChange`, the Route53 cleanup test). Add `TestSingleFamilyKeepsOtherRecord` and a config test that a leftover `CLEANUP_STALE_RECORD=true` is ignored. Verify the update test fails if the core deletes the other record.
- [x] 1.2 Remove `cleanup_stale_record` from `homeddns/config.yaml` and `homeddns/translations/en.yaml`. Verify the add-on option test still passes.

## 2. Shrink the provider interface

- [ ] 2.1 Remove `Get`, `Delete` and `ErrNotFound` from `internal/provider`, and `Get`/`Delete` from the fake. Rewrite `providertest.RunContract` to check upserts only, including that an AAAA upsert leaves the A record alone. Verify `mise run test`.
- [ ] 2.2 Remove `Get` and `Delete` from netcup (and the delete flag), Cloudflare and Route53, keep Route53's not-found handling package-internal, and adapt the provider tests. Move the reads and teardown of the Cloudflare and Route53 live tests to helpers in their `live_test.go` files. Verify `mise run test` and `mise exec -- go vet -tags live ./...`.

## 3. Documentation

- [ ] 3.1 Remove the setting from `docs/settings.md`, `docs/addon.md` and the Kubernetes `secret.env.example` files; replace the "Stale record cleanup" section in `docs/how-it-works.md` and the paragraph in `docs/reaching.md` with a note that old records are removed by hand; add a **Breaking:** entry under Removed in `CHANGELOG.md`. Verify `grep -ri cleanup_stale` finds nothing outside the changelog and the archive.

## 4. Verification

- [ ] 4.1 Run `mise run fmt:check`, `mise run test`, `mise run test:race`, `mise exec -- go vet ./...`, `mise exec -- go vet -tags live ./...`, `mise run lint:k8s` and `openspec validate remove-stale-record-cleanup --strict`. Verify all pass.

## Workflow follow-up

- Archive the change (delete `openspec/specs/stale-record-cleanup/`, update the Cloudflare spec's purpose) and open a pull request after the maintainer's OK.
