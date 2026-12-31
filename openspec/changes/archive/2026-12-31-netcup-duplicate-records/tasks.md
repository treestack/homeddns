# Tasks

## 1. Serialise updates per hostname

- [x] 1.1 Add a per-hostname lock to `update.Service`: waiting is bounded by the request context (after the provider time limit is applied), entries are removed when no update uses them. On a timeout while waiting, answer `911` and record the failure with reason `timeout` and all records not attempted. Add tests: two concurrent updates of one hostname never overlap in the provider and an initially missing record ends up once; different hostnames run concurrently; waiting past the limit answers `911` with reason `timeout` and no provider call. Verify the overlap test fails without the lock, and `mise run test:race`.

## 2. netcup duplicates

- [x] 2.1 Restore the `deleterecord` flag on `dnsRecord`; make `Upsert` collect all records of the name and type, replace the first and delete the others in one `updateDnsRecords` call, and report "unchanged" only for exactly one record with the requested destination. Teach the fake API to delete. Add tests for both duplicate scenarios. Verify they fail against the old `find`.

## 3. Documentation

- [x] 3.1 Add a Fixed entry to `CHANGELOG.md` (duplicate netcup records converge; concurrent updates of one hostname no longer create duplicates). Mention in `docs/how-it-works.md` (or the closest page) that updates of one hostname are processed one at a time and duplicates of the updated type are removed.

## 4. Verification

- [x] 4.1 Run `mise run fmt:check`, `mise run test`, `mise run test:race`, `mise exec -- go vet ./...`, `mise exec -- go vet -tags live ./...` and `openspec validate netcup-duplicate-records --strict`. Verify all pass.
