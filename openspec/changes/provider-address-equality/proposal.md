# Proposal

## Why

netcup and Route53 decide whether a record already holds the requested
address by comparing strings (`existing[0].Destination == record.Value`,
`vals[0] == record.Value`). `2a01:4f8:0:0:0:0:0:10` and `2a01:4f8::10`
are the same address but different strings, so whenever the provider
returns a non-canonical spelling — or a record was created by hand — every
update writes again and answers `good`: pointless API calls, a last-change
time that is never right, and needless pressure on netcup's rate limit.
Cloudflare already compares parsed addresses (`sameAddress`). Issue #53.

## What Changes

- Record values are compared as addresses, not as strings, in every
  provider: equal addresses in different spellings count as unchanged.
- The comparison Cloudflare already had moves to `internal/provider` as
  one exported helper the three providers share, so a fourth provider
  inherits it instead of reinventing it.
- The provider contract test gains a case for a record that holds the
  requested address in another spelling.
- Values that are not addresses keep being compared case-insensitively as
  before, so the helper stays usable for record types beyond A and AAAA.

## Capabilities

### New Capabilities

<!-- none -->

### Modified Capabilities

- `provider-plugin-system`: "Upsert reports whether anything changed"
  states that two values are the same when they denote the same address,
  whatever their spelling, with a scenario for it.

## Impact

- `internal/provider`: new `SameValue` helper with its own tests.
- `internal/provider/cloudflare`: drops the local `sameAddress`.
- `internal/provider/netcup`, `internal/provider/route53`: compare through
  the helper.
- `internal/provider/providertest`: one more contract case, which every
  provider's test suite picks up.
- `CHANGELOG.md`: an entry under `Unreleased` → `Fixed`.
- No setting, endpoint or output changes.
