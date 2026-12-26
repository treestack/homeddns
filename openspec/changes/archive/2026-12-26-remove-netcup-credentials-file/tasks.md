# Tasks

## 1. Remove the credentials file

- [x] 1.1 Remove the file fallback from `internal/provider/netcup/credentials.go` (`credentialsFile`, `userHome`, `fill`, `readCredentialsFile`), and make the incomplete-credentials error name the three settings and their `_FILE` variants. Verify with netcup tests: all settings set, a credentials file present but ignored, the error naming the settings and `_FILE` without credential values; file-based tests removed.
- [x] 1.2 Remove the credentials file from the netcup section of `docs/providers.md`, pointing to `<NAME>_FILE` instead, and add a `Removed` entry marked **Breaking:** with the migration to `CHANGELOG.md`. Verify that `grep -rn netcup_credentials` finds only the CHANGELOG entry and the archived specs.

## 2. Verification

- [x] 2.1 Run `mise run fmt:check`, `mise run test`, `mise exec -- go vet ./...`, `mise exec -- go vet -tags live ./...` and `openspec validate remove-netcup-credentials-file --strict`. Verify all pass.

## Workflow follow-up

- Archive the change.
