# Tasks

## 1. Reject malformed update parameters

- [x] 1.1 In `updateHandler`, parse the query with `url.ParseQuery(r.URL.RawQuery)` and answer `911` on an error or when `hostname`, `myip` or `myipv6` appears more than once, before calling the update service; count the response in the metrics and log a warning without the query or its values. Verify with `TestMalformedUpdateParameters` (undecodable, repeated, malformed second address, malformed query with invalid hostname, empty `myip`), checking that the provider is not called and the status history stays empty, and that the test fails without the change.
- [x] 1.2 Document the rule in `docs/api.md` (Update API list and Responses table) and add a `Fixed` entry to `CHANGELOG.md`. Verify the wording matches the spec.

## 2. Verification

- [x] 2.1 Run `mise run fmt:check`, `mise run test`, `mise run test:race`, `mise exec -- go vet ./...` and `openspec validate reject-malformed-update-query --strict`. Verify all pass.

## Workflow follow-up

- Archive the change and open a pull request after the maintainer's OK.
