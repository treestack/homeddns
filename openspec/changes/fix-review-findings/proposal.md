# Proposal

## Why

A code review found three defects. Route53 stale-record cleanup can write back outdated values into a multi-value record set that changed in the meantime. Requests waiting for the shared netcup session ignore their 30-second limit and can outlast the server's write timeout. And an options file with extra data after the JSON object is accepted although it is invalid.

## What Changes

- Route53: removing one value from a multi-value set becomes one atomic change batch (DELETE of the set as read, CREATE of the remaining values), so a concurrent change makes the delete fail instead of being overwritten.
- netcup: waiting for the shared session respects the request's deadline; a request that runs out of time while waiting fails like any other timeout and answers `911`.
- Configuration: an options file with anything after the JSON object is treated as invalid: a warning is logged and the environment is used alone.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `provider-route53`: "Conditional delete" requires the delete to be atomic.
- `provider-netcup`: "Shared API session" requires waiting for the session to respect the time limit.
- `configuration`: "Options file problems are not fatal" treats trailing data as invalid JSON.

## Impact

- Code: `internal/provider/route53/route53.go`, `internal/provider/netcup/netcup.go`, `internal/config/settings.go`, with tests.
- No setting, API or output format changes.
