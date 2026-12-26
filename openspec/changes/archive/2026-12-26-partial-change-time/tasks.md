# Tasks

## 1. Change time after a partial failure

- [x] 1.1 Set the last change time in `status.Store.RecordFailure` when it stores a changed address. Verify with store tests: a partial failure sets the change time, and a failure without a changed record keeps it.
- [x] 1.2 Update `docs/api.md` (a record changed before the failure also updates "changed") and the `Changed` entry in `CHANGELOG.md`. Verify that the wording matches the spec.

## 2. Verification

- [x] 2.1 Run `mise run fmt:check`, `mise run test`, `mise run test:race`, `mise exec -- go vet ./...` and `openspec validate partial-change-time --strict`. Verify all pass.

## Workflow follow-up

- Archive the change on the same branch as `failure-reasons` (PR #22).
