# Proposal

## Why

A feature-parity check against the original HomeDDNS found two behaviours that users may rely on and that the rewrite lost. `homeddns --port 9000` started the server before, because flags without a command went to the default command; now it is a usage error. And a request to `/nic/update/` with a trailing slash was a standard update before; now it is read as a path update for the hostname `nic/update/` and answers `notfqdn`. Some router firmware sends that path.

## What Changes

- Server flags given without a command (e.g. `homeddns --port 9000`) start the server with them, as `homeddns server --port 9000` does. `--help` and `--list-providers` stay global options.
- `GET /nic/update/` and any path below it are handled as the standard update endpoint.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `cli`: "Server is the default command" also covers server flags without a command.
- `update-api`: "Standard update endpoint" and "Path update endpoint" cover paths below `/nic/update/`.

## Impact

- Code: `main.go`, `internal/server/server.go`, with tests.
- No setting or response changes.
