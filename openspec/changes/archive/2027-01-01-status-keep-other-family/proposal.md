# Proposal

## Why

A router that sends IPv4 and IPv6 in two separate requests — the common
setup now that `CLEANUP_STALE_RECORD` is gone and both families survive
side by side — makes `/status` alternate between the two: the page, its
JSON and the `last_failure` records show only the family of the last
request, although DNS holds an A *and* an AAAA record. `Store.Record`
(`internal/status/status.go:98`) replaces the whole address list, while
`Store.RecordFailure` right below it already merges per family, so a
failure shows more than a success. Issue #51.

## What Changes

- A `good` or `nochg` update replaces only the stored addresses of the
  address families it carries and keeps the stored address of every other
  family, the way a `911` already does.
- The stored addresses stay sorted IPv4 first, so a merged entry is
  ordered like one written by a single dual-stack request.
- A family once stored stays in the entry until the server restarts:
  nothing deletes records any more, so an address only leaves the page
  when an update of that family replaces it. Accepted consequence.
- No setting, endpoint or output format changes; an entry written by a
  dual-stack request looks exactly as before.

## Capabilities

### New Capabilities

<!-- none -->

### Modified Capabilities

- `status-dashboard`: the "Update history in memory" requirement gains the
  per-family merge for a successful update, with a scenario for a router
  that sends the two families in separate requests.

## Impact

- `internal/status/status.go`: `Store.Record` merges per family and sorts,
  reusing what `RecordFailure` does.
- `internal/status/status_test.go`: a test for two single-family updates
  in a row, which fails before the change.
- `CHANGELOG.md`: an entry under `Unreleased` → `Fixed`.
- No change to `internal/update`, the page template, the JSON shape or
  `docs/`: the page already promises "its current addresses", which only
  now holds for single-family routers.
