# Tasks

## 1. Project setup

- [x] 1.1 Add `LICENSE` (MIT, "Copyright (c) 2026 The HomeDDNS contributors") and verify the file contains the full MIT text
- [x] 1.2 Create `go.mod` (module `github.com/treestack/homeddns`) and `mise.toml` pinning Go, with `CGO_ENABLED=0` and tasks `fmt`, `tidy`, `test`, `build` (static, `-trimpath -ldflags "-s -w -X main.version=…"`), `run`; verify `mise run build` produces a binary from a stub `main.go`
- [x] 1.3 Add `.gitignore` (binaries, `dist/`, `.env.local`) and a short `README.md` covering build, test and run with mise; verify `git status` shows no build artifacts after `mise run build`

## 2. Logging

- [x] 2.1 Implement `internal/logging`: slog text handler on stdout, `LevelVar`, level parsing (`debug|info|warn|warning|error`, `true`/`1` = debug, else info); verify with table tests for parsing and a buffer test that filtered levels are not written
- [x] 2.2 Add the redaction helper for sensitive option names (`password`, `secret`, `key`, `token`, `hash`, `customer_number`); verify with table tests

## 3. Provider plugin system

- [x] 3.1 Implement `internal/provider`: `Record`, `ErrNotFound`, `Provider` interface, `Settings` lookup type and `Factory`; verify the package compiles and is documented
- [x] 3.2 Implement the registry: `Register` (panics on duplicates), lookup with case-insensitive names and the `route53` alias, sorted `List`, default selection (`netcup_ccp`, else the single provider, else error); verify with tests for duplicates, aliases, unknown names (error lists providers) and each default rule
- [x] 3.3 Add an in-memory fake provider for tests (records map, call log, injectable errors) in a test-only package; verify it satisfies the contract with a shared contract test (get missing → `ErrNotFound`, upsert changed/unchanged, conditional delete)

## 4. Configuration

- [x] 4.1 Implement the settings lookup in `internal/config`: Home Assistant options file (key mapping, text conversion, non-empty option wins, problems logged as warnings with permission hint); verify with tests using temp files for precedence, empty fall-through, invalid JSON and missing file
- [x] 4.2 Implement `Config` loading and validation: required auth settings, `PORT` 1–65535, positive `DNS_TTL`, booleans, `DOMAIN` normalisation, `ALLOWED_HOSTNAMES`, `TRUSTED_PROXIES` (via `clientip` parsing from 6.1, or a parse function placed here and reused), cert path resolution and existence check, provider selection; verify each configuration spec scenario with a test
- [x] 4.3 Log the configuration summary without secrets; verify with a log-capture test that no configured secret value appears at debug level

## 5. Hostname policy

- [x] 5.1 Implement normalisation and validation in `internal/hostname` (lower-case, `%2a`, trailing dot, label rules, wildcard position, length); verify with table tests for every hostname-policy validation scenario
- [x] 5.2 Implement zone detection (`DOMAIN` first, then Public Suffix List; apex → `@`; public suffix → error) and relative-name computation; add `golang.org/x/net`; verify with table tests including `example.co.uk`, delegated `dyn.example.com` and apex
- [x] 5.3 Implement allowlist parsing and matching (exact, `*.suffix` at any depth, literal wildcard, suffix itself excluded, empty = allow all); verify with table tests for each allowlist scenario

## 6. Client address

- [x] 6.1 Implement `internal/clientip` parsing (whitespace, brackets, IPv4-mapped → IPv4, zone IDs rejected) and the trusted-proxy list parser; verify with table tests
- [x] 6.2 Implement the public-address check with all excluded ranges; verify with a table test covering one address per range plus public IPv4 and IPv6 addresses
- [x] 6.3 Implement the resolver (peer unless trusted; `X-Forwarded-For` right-to-left over all headers, ports allowed, all-trusted → leftmost, invalid entry → error); verify with tests for spoofing, ingress chains, multiple headers and invalid entries

## 7. Authentication

- [x] 7.1 Implement the failure limiter (fixed 15-min window, 10 failures, reset on success, prune above 1024, injectable clock); verify with clock-driven tests for blocking, window expiry, reset and pruning
- [x] 7.2 Implement the Basic Auth middleware (digest + constant-time compare of both fields, 401 with `WWW-Authenticate`, 429 with `Retry-After: 900` before credential parsing, warning logs with client address only); verify with `httptest` tests for each authentication scenario, including a log check that the supplied password is absent

## 8. Update core

- [x] 8.1 Implement `internal/update` input/result types and address selection (explicit `myip`/`myipv6`, one per family, `myipv6` must be IPv6, automatic client address, public check with `ALLOW_PRIVATE_IPS`); verify with table tests for every client-address selection scenario
- [x] 8.2 Implement the update flow in the spec order (hostname → allowlist → zone → addresses → provider upserts with shared 30 s context → `good`/`nochg`/`911`, partial dual-stack logging); verify with fake-provider tests for good, nochg, dual stack, provider error, partial failure and timeout
- [x] 8.3 Implement stale-record cleanup (opt-in, single-family success only, read-then-conditional-delete, errors only logged); verify with fake-provider tests for every stale-record-cleanup scenario

## 9. HTTP server

- [x] 9.1 Implement the mux in `internal/server`: `/health` (any method, no auth), `/nic/update` and catch-all path endpoint behind auth, GET-only (405), request → update input (hostname from query or decoded path, client address from resolver), result → `text/plain` response with status codes and address suffix per endpoint kind; verify with `httptest` tests for each update-api scenario
- [x] 9.2 Implement the server lifecycle: dual-stack listen on `:<port>`, optional TLS, 15/15/60 s timeouts, SIGINT/SIGTERM graceful shutdown within 30 s, provider `Close` on shutdown and on listen failure, empty-allowlist startup warning; verify with a test that a busy port returns an error and closes the fake provider, and a test that shutdown closes the provider

## 10. netcup provider

- [x] 10.1 Implement credential loading (settings, then `~/.homeddns/netcup_credentials` with comments, unknown-key errors naming file and line, incomplete → error naming settings and path, no values in errors); verify with tests using a temp home directory
- [x] 10.2 Implement the API client (JSON envelope, size-limited body, HTTP/API errors naming the action, rate-limit warning) and the session handling (single mutex, 10-min idle replacement, retry once after rejection, logout on `Close`); verify with an `httptest` fake netcup server for reuse, idle replacement, concurrent first use, retry, persistent rejection, rate limit and logout
- [x] 10.3 Implement `Get`, `Upsert` (delta-only, existing ID, no write when unchanged, TTL ignored) and conditional `Delete` (delete flag) with relative names and case-insensitive matching; verify with fake-server tests asserting the exact request payloads, and the shared contract test from 3.3
- [x] 10.4 Register as `netcup_ccp` and add `internal/providers/netcup.go` with `//go:build !single_provider || netcup_ccp`; verify `go build -tags single_provider,netcup_ccp` and a default build both list `netcup_ccp`, and `-tags single_provider` alone lists none

## 11. CLI

- [x] 11.1 Implement `main.go` dispatch with the standard `flag` package: no args → `server`, `server --port`, `update <hostname> --type A|AAAA`, `version`, `--list-providers` (both without loading settings), errors to stderr with non-zero exit; verify with tests for dispatch and the port-flag precedence
- [x] 11.2 Implement the `update` command: `DOMAIN` required, public-address lookup per family (IPv4-only / IPv6-only service, single address of the right family, 30 s total), upsert through the provider, changed/unchanged logged; verify with an `httptest` lookup service and the fake provider
- [x] 11.3 Extend `README.md` with the commands, settings table and response codes as implemented; verify every documented setting name and default matches `internal/config`

## 12. Integration checks

- [ ] 12.1 Run `mise run fmt`, `go vet ./...` and `mise run test` (with `-race` where cgo is available); verify all pass
- [ ] 12.2 Start the built binary with a fake netcup endpoint (or the fake provider via a test build) and exercise `/health`, a standard update, a path update, a wrong password and `version`/`--list-providers` with curl; verify the responses match the update-api and cli specs
- [ ] 12.3 Run `openspec validate add-core-dyndns-server --strict`; verify it passes

## Workflow follow-up

- Follow-up changes: AWS Route53 provider, packaging (ko image, Home Assistant add-on, Kubernetes manifests, GoReleaser), CI and release flow, user documentation.
- Archive this change after review and implementation are complete.
