# Proposal

## Why

The update handler reads its parameters with `r.URL.Query().Get(...)`. `URL.Query()` silently drops pairs that fail to decode, and `Get` returns the first of repeated values. A broken `myip=%zz` therefore falls back to the client address, a repeated `myip` updates the first value, and `myip=8.8.8.8&myipv6=%zz` updates only the A record. A malformed request must never change DNS (#49).

## What Changes

- An update request whose query string cannot be decoded is answered with `911` without calling the provider.
- An update request that repeats `hostname`, `myip` or `myipv6` is answered with `911` without calling the provider.
- The check runs after the method check and before the hostname check, so these requests are counted in `homeddns_updates_total` but not added to the status history.
- An empty value such as `myip=` keeps counting as absent.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `update-api`: new requirement for well-formed update parameters; the request processing order and the error statuses include it.

## Impact

- Code: `internal/server/server.go` (update handler).
- Docs: `docs/api.md` (Update API, Responses), `CHANGELOG.md` (Fixed).
- Routers that send a malformed query, for example an unencoded `%` in an extra parameter, now get `911` instead of an update.
