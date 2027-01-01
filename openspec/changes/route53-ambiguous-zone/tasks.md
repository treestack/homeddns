# Tasks

## 1. Refuse an ambiguous zone

- [x] 1.1 Add tests to `internal/provider/route53/zones_test.go`: two
  public zones of one name fail with an error naming the hostname, both
  IDs and `ROUTE53_ZONE_ID`, classified `zone_not_found`; the same
  duplicates below a longer unique match still resolve; a private
  duplicate still resolves; `ROUTE53_ZONE_ID` skips the check. Run
  `mise run test ./internal/provider/route53/...` and see them fail.
- [x] 1.2 Let `zoneFor` collect the IDs of the longest matching name and
  fail when there is more than one; the package tests pass, the zone
  cache and pagination tests included.

## 2. Documentation

- [x] 2.1 Describe the case in `docs/providers.md` (zone discovery) and
  in `docs/troubleshooting.md` (what the error means, how to find the
  right zone, that `ROUTE53_ZONE_ID` settles it), and add a `Fixed`
  entry to `CHANGELOG.md`. Verify the troubleshooting entry is findable
  by the wording of the error.

## 3. Verification

- [x] 3.1 Run `mise run fmt:check && mise run test && mise run test:race`
  and `mise exec -- go vet ./...`; all pass.
- [x] 3.2 `openspec validate route53-ambiguous-zone --strict` passes and
  every added scenario has a test.
