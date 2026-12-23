# Tasks

## 1. Compatibility

- [x] 1.1 Pass arguments that start with a non-global flag to the server command; verify with tests for `--port 9000`, `--port=9000`, an unknown flag (usage error) and that `--help` and `--list-providers` stay global
- [x] 1.2 Route `/nic/update/` and paths below it to the standard endpoint; verify with a server test

## 2. Verification

- [x] 2.1 Run `mise run fmt:check`, `go vet ./...`, `mise run test`, `mise run test:race` and `openspec validate restore-cli-and-path-compat --strict`; verify all pass
