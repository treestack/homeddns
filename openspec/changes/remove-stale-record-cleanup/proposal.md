# Proposal

## Why

With `CLEANUP_STALE_RECORD=true`, an update of one address family deletes the other family's record (#36). A dyndns2 request with only one family does not tell whether the client lost the other one: separate updaters per family (router for IPv4, another service for IPv6) delete each other's records even one after the other, and concurrent requests can delete both records while both answer `good`. The cleanup also costs extra provider calls, and its outcome is invisible on `/status` and in the metrics. It is removed without replacement before 1.0.

## What Changes

- **BREAKING:** the setting `CLEANUP_STALE_RECORD` and the add-on option `cleanup_stale_record` are removed. A leftover value is ignored like any unknown environment variable; HomeDDNS never deletes records.
- An update only creates or replaces the records of the families it carries; the other family's record stays as it is.
- The provider interface drops `Get` and `Delete`, which only the cleanup used: providers offer a name, upsert and close. The netcup delete flag, the Cloudflare and Route53 conditional deletes and `provider.ErrNotFound` go with them.
- The contract tests check upserts only, including that an upsert of one family leaves the other alone. The Cloudflare and Route53 live tests read and remove their test records through package-internal helpers.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stale-record-cleanup`: removed entirely.
- `configuration`: `CLEANUP_STALE_RECORD` leaves the list of settings.
- `home-assistant-addon`: the option description scenario no longer names `cleanup_stale_record`.
- `provider-plugin-system`: the contract no longer includes reading or deleting a record.
- `provider-cloudflare`, `provider-route53`, `provider-netcup`: their delete requirements are removed.
- `update-api`: an update keeps the record of the family it does not carry.

## Impact

- Code: `internal/update`, `internal/config`, `main.go`, `internal/provider` (interface, fake, contract), all three providers and their tests.
- Add-on: `homeddns/config.yaml`, `homeddns/translations/en.yaml`.
- Docs: `docs/settings.md`, `docs/how-it-works.md`, `docs/reaching.md`, `docs/addon.md`, the Kubernetes `secret.env.example` files, `CHANGELOG.md` (Removed, **Breaking:**).
- Users who relied on the cleanup must delete a record of a family they no longer use by hand at their DNS provider.
