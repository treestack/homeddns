# Proposal

## Why

After a rollout there is no quick way to see which HomeDDNS version is running, short of reading the startup log. The status page is behind a login already, so it can show the version without exposing it to the public.

## What Changes

- The status page shows the running version (as printed by `homeddns version`) in its footer.
- `/health` and unauthenticated responses stay without a version.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `status-dashboard`: new requirement that the status page shows the running version.

## Impact

- Code: `main.go`, `internal/server` (`Config.Version`, status view and template).
- Docs: `docs/api.md` (Status page), `CHANGELOG.md`.
