# Tasks

## 1. Shared comparison helper

- [x] 1.1 Add `SameValue` to `internal/provider` with the behaviour of
  Cloudflare's `sameAddress`, and a table test in
  `internal/provider/value_test.go` covering equal spellings of one IPv6
  address, IPv4 against IPv4-in-IPv6, differing addresses and non-address
  values in mixed case. Run `mise run test ./internal/provider/...`.
- [x] 1.2 Add an "equivalent spelling" case to
  `providertest.RunContract`: upsert the expanded IPv6 spelling, then the
  compact one and expect "unchanged". Run `mise run test ./...` and see
  netcup and Route53 fail, Cloudflare pass.

## 2. Use it in every provider

- [x] 2.1 Let netcup's `Upsert` compare with `provider.SameValue` instead
  of `==`; `mise run test ./internal/provider/netcup/...` passes,
  contract case included.
- [x] 2.2 Let Route53's `Upsert` compare with `provider.SameValue`;
  `mise run test ./internal/provider/route53/...` passes.
- [x] 2.3 Replace Cloudflare's local `sameAddress` with the helper and
  drop now-unused imports; `mise run test ./internal/provider/cloudflare/...`
  passes.
- [x] 2.4 Let `providertest.Fake` compare the same way, so the fake every
  other package tests against behaves like a real provider;
  `mise run test ./internal/provider/providertest/...` passes.

## 3. Changelog

- [x] 3.1 Add a `Fixed` entry under `Unreleased` in `CHANGELOG.md` saying
  that a record written in another spelling no longer counts as a change;
  verify it describes what users see (`nochg` instead of `good`, fewer
  API calls), not the helper.

## 4. Verification

- [x] 4.1 Run `mise run fmt:check && mise run test && mise run test:race`
  and `mise exec -- go vet ./...`; all pass.
- [x] 4.2 `openspec validate provider-address-equality --strict` passes
  and the new contract case covers the added scenario.
