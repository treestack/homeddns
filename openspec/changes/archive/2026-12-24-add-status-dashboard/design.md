# Design

## State

`internal/status.Store` is a mutex-guarded map from normalised hostname to an entry: addresses (IPv4 first), last status, last seen, last changed. `update.Service` gets an optional `Status` field (nil = no recording) and records after the provider calls:

- `good`: addresses, status, seen and changed set to now.
- `nochg`: addresses, status and seen; changed is kept. For a hostname not yet in the store it stays zero and the page shows "—", since the change happened before the server started.
- provider `911`: status and seen; addresses and changed are kept.

Requests rejected before the provider (`notfqdn`, `nohost`, rejected address) are not recorded: they carry no trustworthy hostname/address pair and would let anyone with credentials fill the page with junk.

The store holds at most 256 hostnames; when full, the entry seen longest ago is dropped. The clock is injectable for tests.

## Page

Server-rendered with `html/template` and embedded via `embed`; inline CSS, no JavaScript, no external resources. Light and dark through `prefers-color-scheme`. Times are shown relative ("3 min ago") with the absolute UTC time in a `<time>` element's `title`. The page refreshes itself every 60 s with `<meta http-equiv="refresh">`. Responses set `Cache-Control: no-store` and a CSP of `default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'`.

## Auth and routing

`/status` uses the same Basic-auth middleware and failed-login limiter as the update endpoints. Only GET and HEAD are allowed (405 otherwise).
