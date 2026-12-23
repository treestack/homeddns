# Proposal

## Why

HomeDDNS gives no way to see what it last did: which hostnames were updated, to which addresses, and when. Users have to read logs or query DNS. A small status page answers "is my router still updating?" at a glance.

## What Changes

- Successful and failed updates that reach the provider are remembered in memory per hostname: current addresses, last result, time of the last update request and time of the last change. The memory resets when the server restarts.
- New authenticated page `GET /status` shows these entries as a simple HTML dashboard.
- `/status` is no longer read as a path update (it was never a valid hostname, so it always answered `notfqdn`).

## Capabilities

### New Capabilities
- `status-dashboard`: the in-memory update history and the `/status` page.

### Modified Capabilities
- `update-api`: "Path update endpoint" excludes `/status`.
- `authentication`: "Basic authentication on update endpoints" also covers `/status`.

## Impact

- Code: new `internal/status` package, `internal/update` records results, `internal/server` serves the page, `main.go` wires it.
- No new setting, no new dependency. README documents the page.
