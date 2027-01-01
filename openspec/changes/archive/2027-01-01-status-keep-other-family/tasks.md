# Tasks

## 1. Merge the addresses of a successful update

- [x] 1.1 Add tests to `internal/status/status_test.go`: an IPv4-only
  update after an IPv6-only one keeps both addresses with IPv4 first, a
  second update of one family replaces only that family's address, and a
  dual-stack update still yields exactly the addresses it carries. Run
  `mise run test ./internal/status/...` and see them fail.
- [x] 1.2 Let `Store.Record` replace only the families of `addresses` and
  keep the other family's stored address, sorted with `ipv4First`, reusing
  the merge `RecordFailure` does (a shared helper on `*entry`, since both
  now do the same). Run `mise run test ./internal/status/...`.
- [x] 1.3 Check the JSON and page output for a merged entry: extend or add
  a case in the `/status` handler tests covering a hostname whose two
  families arrived in separate requests. Run `mise run test ./...`.

## 2. Changelog

- [x] 2.1 Add a `Fixed` entry under `Unreleased` in `CHANGELOG.md` for
  routers that send the families in separate requests, written for users;
  verify it names what they see on `/status` rather than the function.

## 3. Verification

- [x] 3.1 Run `mise run fmt:check && mise run test && mise run test:race`
  and `mise exec -- go vet ./...`; all pass.
- [x] 3.2 Check the change against its delta:
  `openspec validate status-keep-other-family --strict` passes and every
  scenario of "Update history in memory" has a test.
