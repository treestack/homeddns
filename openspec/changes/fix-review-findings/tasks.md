# Tasks

## 1. Fixes

- [x] 1.1 Route53: remove a value from a multi-value set with one change batch (DELETE of the set as read, CREATE of the remaining values); verify with a fake-API test that changes the set between read and write, plus the existing delete tests
- [ ] 1.2 netcup: replace the session mutex with a lock that waits with the request's context; verify with a test where one call blocks and a second one with a short deadline returns a deadline error in time without an API call, plus the race tests
- [ ] 1.3 Options file: reject data after the JSON object; verify with tests for trailing text, two objects and trailing whitespace (accepted)

## 2. Verification

- [ ] 2.1 Run `mise run fmt:check`, `go vet ./...`, `mise run test`, `mise run test:race` and `openspec validate fix-review-findings --strict`; verify all pass
