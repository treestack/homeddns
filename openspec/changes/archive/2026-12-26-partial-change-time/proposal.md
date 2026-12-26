# Proposal

## Why

When one record of a dual-stack update changes and the other fails, the history stores the new address but keeps the old last change time. The page's "changed … ago", the JSON `last_change` and `homeddns_last_change_timestamp_seconds` then show a time from before the address they sit next to. The docs and the metric already call it the time of the last record change.

## What Changes

- The last change time is the time a record last changed: a `good`, or a `911` that changed a record before another one failed.
- A `911` that changed no record keeps the last change time, as before.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `status-dashboard`: "Update history in memory" defines the change time as the last record change. "Failed updates in history" sets it when a record was changed before the failure.

## Impact

- Code: `status.Store.RecordFailure` sets the change time when it stores a changed address.
- Docs: `docs/api.md` (status page, why an update failed), `CHANGELOG.md`.
- The page, the JSON and the metric pick it up without further changes.
