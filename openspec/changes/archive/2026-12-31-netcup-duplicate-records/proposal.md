# Proposal

## Why

Two defects let a hostname end up with several records of one type (#33):

- Each provider upsert reads the current records and then writes in a separate call. Two concurrent updates for the same hostname, for example a router that retries after a timeout while its first request is still running, both see "missing" and both create a record. netcup and Cloudflare are affected; Route53 writes record sets and is not.
- netcup updates only the first matching record. A second A record for `home` keeps pointing to the old address forever, and DNS answers with both.

## What Changes

- The core processes updates of the same hostname one after another. Updates of different hostnames still run in parallel. Waiting counts against the request's 30-second time limit; an update that runs out of time while waiting answers `911` and is recorded as `timeout`.
- netcup collapses duplicates: when a zone holds several records of the updated name and type, the first is replaced and the others are deleted in the same `updateDnsRecords` call (`deleterecord`). The upsert reports "unchanged" only when exactly one record exists with the requested value.
- The provider contract states that an upsert leaves exactly one record of the name and type. Cloudflare and Route53 already behave so.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `update-api`: updates of one hostname are serialised; the "no deletes" rule is narrowed to other families, because duplicates of the updated family are removed.
- `provider-plugin-system`: an upsert leaves exactly one record of the name and type.
- `provider-netcup`: delta updates also carry deletes for duplicates of the same name and type.

## Impact

- `internal/update`: per-hostname lock in `Service`, waiting bounded by the request context.
- `internal/provider/netcup`: `deleterecord` flag again, duplicate handling in `Upsert`; the fake API learns to delete.
- Not covered: several HomeDDNS instances writing the same zone. The documented deployments run one instance.
- `providertest.RunContract` gets no duplicates case: it starts from an empty zone and the provider interface has no way to create duplicates. Each provider tests duplicates against its fake API instead.
- No configuration change, no migration. Existing duplicates at netcup disappear with the next update that changes or confirms the address.
