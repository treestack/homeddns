# Design

## Context

- `update.Service.Apply` handles the request in this order: validate the hostname, check the allowlist, find the zone, select the addresses (`SelectAddresses` returns plain errors), then upsert A before AAAA. It calls `status.Store.Record(name, result, addresses)` only for results that reached the provider. On `911` the store keeps its old addresses, even when the A record had already changed.
- Provider errors are plain wrapped errors:
  - netcup has an `apiError` with a status code and knows 4013 (rate limit).
  - Cloudflare builds `HTTP <status>: …` errors in `responseError`.
  - Route53 wraps SDK errors, whose codes are available through `smithy.APIError`.
- The status page and its JSON render from `status.Entry`. The metrics read the same entries.

## Goals / Non-Goals

**Goals:**
- One fixed vocabulary of nine reasons, the same in the history, on the page and in the JSON.
- Provider error texts reach only the log.
- Partial dual-stack results are stored and described exactly.

**Non-Goals:**
- Changing the router's response, or adding the reason to it. Routers only understand the dyndns2 words.
- A reason label on the metrics. It can be added later from the same history.
- Recording `nohost`/`notfqdn`, or failures of the stale-record cleanup, which never answer `911`.
- Persisting failures across restarts.

## Decisions

### Reasons live in two layers

- **`provider.Reason`:** what a provider or the transport can tell, namely `credentials_rejected`, `rate_limited` and `zone_not_found`. Providers mark these with `provider.Failure(reason, err)`, which returns an error that keeps `err`'s text and unwraps to it, so `errors.As` for netcup's `apiError` still works. `provider.Classify(err)` returns the marked reason or, if there is none, recognises:
  - `timeout`: `context.DeadlineExceeded`, or a `net.Error` with `Timeout()`, which includes `http.Client` timeouts and netcup's session wait
  - `provider_unreachable`: a `*net.OpError` or `*net.DNSError` in the chain
  - `provider_error`: anything else
- **`status.Reason`:** the full list of nine. It adds the three address reasons, which `update` sets itself. The ids are the same strings, so converting from `provider.Reason` is a plain conversion, covered by a test that keeps the lists aligned.
- *Alternative:* a single `internal/failure` package for both. Rejected: providers would import a concept (address rejection) that isn't theirs, for no saving.

### Address rejections carry a typed error

`SelectAddresses` returns an `*AddressError{Reason, Addr, Kind}`. `Kind` is the text from `clientip.NonPublicReason`, which is itself a fixed list such as "carrier-grade NAT address (RFC 6598)". The log message stays as it is today. The message for `address_not_public` is built from the address and the kind, which are both safe to show: the address is what the router sent, and the kind is predefined.

### The store records failures separately

`status.Store` gets `RecordFailure(name, Failure, changed []netip.Addr)`:
- It sets the status to `911` and the time of the last update, and keeps the last change time.
- It replaces the stored address of each family present in `changed`.
- It stores `Failure{Time, Reason, Addr, Kind, Records []RecordOutcome}` as `LastFailure`.

`Record` stays for `good`/`nochg` and keeps `LastFailure`. A new hostname that's rejected for its address gets an entry with no addresses. The 256-entry bound and the allowlist limit how many there can be.
- *Alternative:* one `Record(name, Result)` with optional fields. Rejected: the success path would have to construct failure fields it never uses, and the merge rule only applies to failures.

### Outcomes are collected in `Apply`

The upsert loop builds a `RecordOutcome{Type, Addr, Result}` for each address: `changed` or `unchanged` when the upsert succeeded, `failed` for the one that errored, and `not attempted` for any after it. On failure, `Apply` passes the outcomes, `provider.Classify(err)` and the changed addresses to `RecordFailure`. The log line keeps the full error.

### Messages are fixed text in the server

`internal/server` holds a `map[status.Reason]string` of messages. Examples: "The DNS provider rejected the credentials or the token lacks permission"; "The DNS provider did not answer in time". The page and the JSON use the same map. The record lines are generated the same way: "IPv4 updated to 198.51.0.20", "IPv4 198.51.0.10 already up to date", "IPv6 2a01:4f8::2 failed", "IPv6 2a01:4f8::2 not attempted". Every message comes from the map, so it can't contain provider text.

### Provider mapping

- **netcup:**
  - Every error from the `login` action is marked `credentials_rejected`. Login fails for bad customer numbers, keys and passwords, and the API offers no finer code worth trusting.
  - Status 4013 is marked `rate_limited`, wherever it occurs.
  - Unknown domains have no documented stable code, so they stay `provider_error`. See Open Questions.
- **Route53:** the AWS error codes listed in the spec, read through `errors.As(err, &smithy.APIError)`. "No public hosted zone" and `NoSuchHostedZone` are marked `zone_not_found`. `smithy-go` moves from indirect to direct in `go.mod`; it's already in the build.
- **Cloudflare:** `responseError` marks 401 and 403 as `credentials_rejected` and 429 as `rate_limited`. "No zone for …" is marked `zone_not_found`.

## Risks / Trade-offs

- [403 can also mean the token lacks permission for one zone] → The message says "rejected the credentials or the token lacks permission".
- [A misclassified error shows a misleading reason] → The log line next to it keeps the full provider error. The troubleshooting docs say to check the log for details.
- [Address rejections now flip `homeddns_last_update_success` to 0] → That's intended: the router really failed to update. It's noted in the CHANGELOG.
- [Hostnames that only ever sent bad addresses occupy history slots] → Only allowed, validated, authenticated requests get recorded, and the 256 bound still applies.

## Open Questions

- netcup's status code for an unknown domain in `infoDnsRecords`. **Resolved during implementation:** the CCP API documentation (`ccp.netcup.net/run/webservice/servers/endpoint.php`) lists no status codes at all, only an example (`2011`). An unknown domain therefore stays `provider_error`. Matching on the message text was rejected as too fragile. The 4013 rate limit is mapped from observed API behaviour, as before.
