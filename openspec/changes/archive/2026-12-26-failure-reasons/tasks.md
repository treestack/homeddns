# Tasks

## 1. Reason vocabulary and classification

- [x] 1.1 Add `provider.Reason` (`credentials_rejected`, `rate_limited`, `zone_not_found`, `timeout`, `provider_unreachable`, `provider_error`), `provider.Failure(reason, err)` (keeps the text, unwraps) and `provider.Classify(err)`. Verify with unit tests: a marked error, a marked error wrapped again, `context.DeadlineExceeded`, an `http.Client` timeout against a stalled `httptest` server, connection refused on a closed port, an unknown error, and `errors.As` still reaching the wrapped error.
- [x] 1.2 Add `status.Reason` with all nine ids. Verify with a test that every `provider.Reason` converts to a defined `status.Reason`.

## 2. Providers mark their failures

- [x] 2.1 netcup: mark `login` errors as `credentials_rejected` and status 4013 as `rate_limited`; check the CCP docs for an unknown-domain code (design: Open Questions). Verify with fake-API tests for a rejected login and a 4013 answer, and that the retry on a rejected session still works.
- [x] 2.2 Route53: mark the AWS error codes from the spec and the missing hosted zone through `smithy.APIError`, then run `go mod tidy`. Verify with fake-API tests for `AccessDenied`, `Throttling` and no matching zone.
- [x] 2.3 Cloudflare: mark 401/403, 429 and the missing zone. Verify with fake-API tests for each.

## 3. Recording failures

- [x] 3.1 Add `status.Failure`, `RecordOutcome` and `Store.RecordFailure(name, failure, changed)`, which keeps unchanged addresses, stores changed ones, keeps the last change time, sets `LastFailure`, and leaves `LastFailure` in place on later `Record` calls. Verify with store tests for each rule, a new hostname that's rejected for its address, and the 256 bound.
- [x] 3.2 Make `SelectAddresses` return `*AddressError{Reason, Addr, Kind}`. Record address rejections in `Apply` after the allowlist and zone checks. Collect the outcomes in the upsert loop and record provider failures with `provider.Classify`. Verify with update tests for every scenario of "Failed updates in history" and "Record outcomes of a failed update", and that the router result (`911` plus addresses) and the log lines are unchanged.

## 4. Page, JSON and docs

- [x] 4.1 Add the fixed message map and the record-line wording in `internal/server`. Show the last failure on the page (prominent while failing, a small line with the time after a later success) and as `last_failure` in the JSON. Verify with server tests for the "Last failure on the status page" and "Last failure in JSON" scenarios, `"last_failure": null`, and that a provider error text containing a secret appears in neither the page nor the JSON.
- [x] 4.2 Document the failure display and the `last_failure` fields in `docs/api.md`, and add one row per reason to `docs/troubleshooting.md` saying what to check. Verify that the JSON example parses and that the reason ids match `status.Reason`.

## 5. Changelog and verification

- [x] 5.1 Add an `Added` entry to `CHANGELOG.md` (failure reasons on the status page and in the JSON; rejected addresses now appear; partial updates store the changed address) and a note that `homeddns_last_update_success` is now 0 after an address rejection. Verify the entries sit under `Unreleased`.
- [x] 5.2 Run `mise run fmt:check`, `mise run test`, `mise run test:race`, `mise exec -- go vet ./...`, `mise exec -- go vet -tags live ./...`, `mise run vuln` and `openspec validate failure-reasons --strict`. Verify all pass.

## Workflow follow-up

- Archive the change and open a pull request after the maintainer's OK.
