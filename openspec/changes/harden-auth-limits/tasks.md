# Tasks

## 1. Failed-login limiter

- [x] 1.1 Change the `auth.Limiter` key to `netip.Prefix` (IPv4 `/32`, IPv6 masked `/64`, zero address in its own bucket) through a `limitKey` helper. Verify with limiter tests for the "Rotating IPv6 addresses", "Neighbouring IPv6 network" and "IPv4 addresses counted separately" scenarios.
- [x] 1.2 Replace `pruneAbove` with time-based pruning (at most once per minute, tracked in `lastPrune`) and a hard cap of 4096 entries that evicts the entry with the earliest window start. Verify with tests: expired entries are removed after a minute passes, 5000 distinct clients leave at most 4096 entries, the newest failure is counted, and the existing `TestLimiterPrunesExpiredEntries` still passes or is adapted.
- [x] 1.3 Add a middleware-level test where a trusted proxy forwards 10 failures from different addresses in one /64 and the 11th request with correct credentials gets 429. Verify it fails on the old limiter and passes on the new one.
- [x] 1.4 Update `docs/security.md` (failed-login limit: IPv6 counted per /64) and the 429 row in `docs/api.md`. Verify the wording matches the spec.

## 2. Literal path for the proxy user header

- [x] 2.1 Add `UserHeaderPath` to `auth.Config` and honour the user header only when `r.URL.EscapedPath()` equals it; an empty value never honours it. Verify with auth tests: the "Percent-encoded path" scenario gives 401, an empty `UserHeaderPath` gives 401, and all existing user-header tests still pass.
- [x] 2.2 Set `UserHeaderPath: "/status"` for the status middleware in `server.Handler`. Verify with a server test (`TestStatusUserHeader`) that `/%73tatus` with the header and no credentials gets 401, and that `/%73tatus` with Basic credentials gets 200 with the status page.

## 3. Documentation and changelog

- [ ] 3.1 In both Traefik examples in `docs/api.md`, add a `headers` middleware that clears the user header (`Remote-User`, `X-Auth-Request-User`) on the router route, with one sentence on why. Verify that the YAML blocks parse with `yq`.
- [ ] 3.2 Add two `Security` entries under `Unreleased` in `CHANGELOG.md`: the failed-login limit now counts IPv6 per /64 and has bounded work and memory; the proxy user header is accepted only on the literal `/status` path. Recommend clearing the header on other proxy routes. Verify the section follows Keep a Changelog.

## 4. Verification

- [ ] 4.1 Run `mise run fmt:check`, `mise run test`, `mise run test:race`, `mise exec -- go vet ./...`, `mise exec -- go vet -tags live ./...`, `mise run vuln` and `openspec validate harden-auth-limits --strict`. Verify all pass.

## Workflow follow-up

- Archive the change: sync the deltas into `openspec/specs/` and move the change to `openspec/changes/archive/YYYY-MM-DD-harden-auth-limits`.
- Open a pull request after the maintainer's OK.
