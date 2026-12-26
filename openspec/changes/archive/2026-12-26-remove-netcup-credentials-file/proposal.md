# Proposal

## Why

The netcup provider fills missing credentials from `~/.homeddns/netcup_credentials`. This predates the `<NAME>_FILE` variants, which now cover every secret setting, including all three netcup credentials. The credentials file has its own format and parser, sits in a home directory that is awkward to mount in the containers, is not watched by secret reload, and fills gaps field by field so that the source of each value is hard to tell.

## What Changes

- **BREAKING:** the netcup provider no longer reads `~/.homeddns/netcup_credentials`. Credentials come only from `NETCUP_CUSTOMER_NUMBER`, `NETCUP_API_KEY` and `NETCUP_API_PASSWORD`, directly or through their `_FILE` variants.
- The error for missing netcup credentials names the three settings and mentions the `_FILE` variants instead of the file.
- Docs and CHANGELOG explain the migration: put each value in its setting, or in a file named by `<NAME>_FILE`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `provider-netcup`: removes "Credentials file fallback". Changes "Credentials from settings" and "Incomplete credentials fail startup" to no longer refer to the file.

## Impact

- Code: `internal/provider/netcup/credentials.go` (file reading removed) and its tests.
- Docs: `docs/providers.md` (netcup section), `CHANGELOG.md` (Removed, **Breaking:**).
- Users who relied on the file: startup fails with an error naming the settings, until they move the values. The add-on and the Kubernetes manifests never used the file.
