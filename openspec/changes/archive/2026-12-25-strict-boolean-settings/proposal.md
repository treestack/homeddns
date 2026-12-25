# Proposal

## Why

Boolean settings are true for `true` or `1` and false for everything else, so
a typo or `SSL=yes` silently turns a feature off. With `SSL` the server then
serves plain HTTP, and Basic Auth passwords cross the network unencrypted.

## What Changes

- **BREAKING**: `ALLOW_PRIVATE_IPS`, `CLEANUP_STALE_RECORD` and `SSL` accept
  only `true`, `1`, `false`, `0` (any capitalisation) or empty (false). Any
  other value fails startup with an error naming the setting.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `configuration`: boolean settings are validated.

## Impact

- `internal/config`, `docs/settings.md`.
- Deployments that set another value such as `no` or `off` no longer start
  until it is changed. The Home Assistant add-on options are typed booleans
  and are not affected.
