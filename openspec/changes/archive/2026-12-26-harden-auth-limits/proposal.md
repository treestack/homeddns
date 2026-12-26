# Proposal

## Why

A security review found two weaknesses in authentication. First, the failed-login limit counts each exact client address. An IPv6 client controls at least a /64, so it can use a fresh address for every guess and is never blocked. Because expired entries are pruned by scanning the whole table on every failure once it holds more than 1024 entries, such a flood also costs CPU under the limiter's lock for every login. Second, Go's router serves percent-encoded paths such as `/%73tatus` as `/status`. A reverse proxy that matches the raw path may route such a request past its login and pass a client-supplied user header through. HomeDDNS then trusts that header, because the request comes from a trusted proxy.

## What Changes

- The failed-login limit counts IPv6 clients per /64 network instead of per address. IPv4 clients are still counted per address.
- The limiter keeps at most 4096 entries. When it is full, a new entry replaces the one with the oldest window. Expired entries are pruned at most once per minute, not on every failure.
- The proxy user header (`STATUS_USER_HEADER`) authenticates a request only when its path is sent literally as `/status`, without percent-encoding. Other spellings that reach the status page still work with Basic credentials.
- Docs: the Traefik examples in `docs/api.md` remove the user header on the route for routers, so a client can never pass its own value through. The examples also explain why.
- CHANGELOG: a Security entry for each fix.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `authentication`: "Failed-login limit" counts IPv6 clients per /64. "Bounded limiter state" gets a hard cap and periodic pruning. "Proxy user header on the status page" requires the literal `/status` path.

## Impact

- Code: `internal/auth` (limiter key, cap, pruning; path check for the user header). `internal/server` (passes the status path to the middleware).
- Tests: `internal/auth/auth_test.go`, `internal/server/server_test.go`.
- Docs: `docs/api.md` (Traefik examples), `CHANGELOG.md`.
- Behaviour visible to users: several IPv6 clients in the same /64 share one failure counter. In practice that means one home network. No settings change.
