# Tasks

## 1. Clients and authentication

- [x] 1.1 Client model (name, password check, allowlist) in `internal/auth`; the `AUTH_USERNAME` client built from the existing settings, unchanged in behaviour; verify existing auth tests pass unchanged
- [x] 1.2 `CLIENTS_FILE` TOML parser (`github.com/BurntSushi/toml`, strict: unknown keys fail) with bcrypt hashes (`golang.org/x/crypto/bcrypt`), errors naming file and line or client, duplicate check across sources, low-cost warning; tests for every error case
- [x] 1.3 Lookup by username with a dummy-hash check for unknown names and at most 4 concurrent bcrypt checks; tests for timing path and the concurrency limit
- [x] 1.4 Add-on `clients` list from the options file; tests

## 2. Allowlist and logging

- [x] 2.1 Authenticated client in the request context; the update service checks that client's allowlist and names it in every outcome log line; tests including another client's hostname (`nohost`)
- [x] 2.2 Required-credentials rule: at least one client from any source; tests for clients-only and half-configured `AUTH_*`

## 3. Command line, add-on and docs

- [x] 3.1 `homeddns hash-password` (no echo on a terminal, cost 12, no settings read); tests
- [x] 3.2 Add-on: `clients` list schema, `auth_username`/`auth_password` optional, translations, DOCS.md
- [x] 3.3 README: clients section (TOML example, `hash-password`, Kubernetes Secret mount, add-on), settings table, security section

## 4. Verification

- [ ] 4.1 Run `mise run fmt:check`, `go vet ./...` (also `-tags live`), `mise run test`, `mise run test:race`, `mise run vuln` and `openspec validate add-per-client-credentials --strict`; verify all pass
