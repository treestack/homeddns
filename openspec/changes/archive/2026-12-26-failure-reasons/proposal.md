# Proposal

## Why

A `911` says only that something went wrong. Finding out what means reading the server log. And a `911` caused by the router's address (private, CGNAT, invalid) doesn't even appear on the status page today, although it's probably the most common confusing case. A dual-stack update where IPv4 changed and IPv6 failed shows up as a plain failure that keeps the old addresses, which hides that half of it worked.

## What Changes

- The status history keeps, per hostname, the **last failure**: when it happened, a reason from a fixed list, and for dual-stack updates what happened to each record (changed, already up to date, failed, not attempted).
- The fixed reasons:
  - `address_not_public`, `address_invalid`, `client_address_unknown`: rejected before the provider
  - `credentials_rejected`, `rate_limited`, `zone_not_found`: classified by the provider
  - `timeout`, `provider_unreachable`: recognised from the error type
  - `provider_error`: anything else
- Each reason has a fixed message. Provider error texts never appear on the status page or in its JSON; they stay in the log as today.
- **Rejected addresses are recorded:** a `911` for a hostname that passed validation and `ALLOWED_HOSTNAMES` but sent an unusable address now appears in the history with its reason. The stored addresses stay unchanged.
- **Partial updates:** if one record changed and the other failed, the history stores the changed address and states which record changed and which failed.
- `/status` shows the reason under the hostname: prominently while the last update failed, as a small "last failure" line after a later success. The JSON gets a `last_failure` object (null if none since start).
- Providers mark the failures they can classify with a typed error. netcup classifies login rejections and its rate limit. Route53 and Cloudflare classify credentials, rate limits and missing zones.
- The router's response is unchanged: still `911`, with the addresses for provider failures.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `status-dashboard`: the history records address rejections, partial results and the last failure; the page and the JSON show it.
- `provider-plugin-system`: providers classify failures through a typed error, and the core recognises timeouts and unreachable providers.
- `provider-netcup`, `provider-route53`, `provider-cloudflare`: each maps its errors to the fixed reasons.

## Impact

- Code:
  - `internal/provider`: a reason type and wrapper, plus a classifier.
  - Each provider marks its classifiable errors.
  - `internal/update`: rejections and partial results are recorded with reasons.
  - `internal/status`: a `LastFailure` per entry.
  - `internal/server`: the page row and the JSON.
- The metrics follow the history: `homeddns_last_update_success` is now 0 after an address rejection as well.
- Docs: `docs/api.md` (status page and JSON fields), `docs/troubleshooting.md` (one row per reason), `CHANGELOG.md`.
- No new dependencies. Route53 uses `smithy-go`'s `APIError`, which the AWS SDK already pulls in.
