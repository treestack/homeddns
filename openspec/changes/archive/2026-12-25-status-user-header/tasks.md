# Tasks

## 1. Setting

- [x] 1.1 Read `STATUS_USER_HEADER` in `internal/config` (trimmed, validated as letters/digits/`-`, stored canonical) and include it in the startup summary; verify with config tests for unset, a valid lower-case name and `Remote User` failing with an error naming the setting

## 2. Authentication

- [x] 2.1 Add `clientip.Resolver.PeerTrusted(*http.Request) bool`; verify with tests for a trusted peer, an untrusted peer, and an untrusted peer that sends `X-Forwarded-For` from a trusted address
- [x] 2.2 Add `UserHeader` to `auth.Config` and accept it in `auth.Middleware` after the limit check (trusted peer, non-empty trimmed value, debug log, no limiter reset); verify with auth tests for every scenario in the "Proxy user header on the status page" and "Failed-login limit applies to the status page" requirements
- [x] 2.3 Pass the setting through `server.Config` and `main.go` to the `/status` middleware only; verify with server tests that `/status` accepts the header from a trusted proxy and `/nic/update` and the path-style endpoint answer 401 with it

## 3. Documentation

- [x] 3.1 README: add `STATUS_USER_HEADER` to the settings table and a "Behind an authenticating proxy" part to the status page section with a Traefik `forwardAuth` example (dedicated `/status` route, `authResponseHeaders`), the warnings about a wide `TRUSTED_PROXIES` range and checking that `/status` redirects to the login, and a note that the add-on does not offer the setting; verify the example YAML parses (`yq`)

## 4. Verification

- [x] 4.1 Run `mise run fmt:check`, `mise run test`, `mise run test:race`, `mise exec -- go vet ./...`, `mise exec -- go vet -tags live ./...` and `openspec validate status-user-header --strict`; verify all pass

## Workflow follow-up

- Archive the change (sync deltas into `openspec/specs/`, move to `openspec/changes/archive/YYYY-MM-DD-status-user-header`).
- Open a pull request after the maintainer's OK.
