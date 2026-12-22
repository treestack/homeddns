# Tasks

## 1. Provider skeleton

- [x] 1.1 Add the AWS SDK v2 modules (`config`, `credentials`, `service/route53`) and create `internal/provider/route53` with the narrow API interface, the client type, `Name()`, a no-op `Close` and a factory registered as `aws_route53` that reads `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN`, `AWS_REGION` and `ROUTE53_ZONE_ID` from the settings lookup; verify with tests that static keys from the settings are used, the region is applied, `/hostedzone/` is stripped, and no key appears in logs or errors
- [x] 1.2 Add `provider_route53.go` (package `main`) (`//go:build !single_provider || aws_route53`), the `aws_route53` tag files for the providers test, and the `single_provider,aws_route53` variant in `mise run test:tags`; verify all three tag variants list the expected providers and that `go list -deps -tags single_provider,netcup_ccp .` contains no `aws-sdk-go-v2` package

## 2. Zones

- [x] 2.1 Implement the in-memory fake Route53 API for tests (zones with private flag, record sets, paging of `ListHostedZones`, start-name/type semantics of `ListResourceRecordSets`, `\052` names, change batches with UPSERT/DELETE validation); verify with its own small tests
- [x] 2.2 Implement zone discovery (all pages, public only, longest suffix at a label boundary, error naming the hostname) and the per-hostname cache (hits only, mutex); verify with tests for delegated subzones, private zones, label boundaries, no match, paging, one listing for repeated updates, a retry after a miss, concurrent lookups under `-race`, and no listing with `ROUTE53_ZONE_ID`

## 3. Records

- [x] 3.1 Implement `Get` (exact name/type match with `\052` normalisation, first value and TTL, `ErrNotFound` for neighbours and missing sets); verify with tests for wildcard and neighbouring records
- [x] 3.2 Implement `Upsert` (unchanged only for exactly one equal value with equal TTL; otherwise one UPSERT with a single value and the TTL); verify with tests for new record, unchanged, TTL change and round-robin replacement, asserting the change batches sent
- [x] 3.3 Implement conditional `Delete` (DELETE of the exact set for a single value, UPSERT of the remaining values for multi-value sets, `ErrNotFound` otherwise) and wrap API errors with operation and hostname; verify with tests for each delete scenario and an access-denied error, plus `providertest.RunContract`
- [x] 3.4 Run the update core against the Route53 provider with the fake API (dual stack, nochg, stale-record cleanup removing an old A record); verify the end-to-end results match the update-api and stale-record-cleanup specs

## 4. Live check and docs

- [x] 4.1 Add the live test (build tag `live`, skipped without `ROUTE53_TEST_HOSTNAME`) and `mise run test:route53`; verify it compiles with `go vet -tags live ./...` and skips cleanly without the variable
- [x] 4.2 Extend `README.md`: Route53 settings (`DNS_PROVIDER`, AWS variables, `ROUTE53_ZONE_ID`), IAM policies with and without zone discovery, IRSA, the Route53-only build and `mise run test:route53`; verify every setting name matches the code
- [ ] 4.3 Ask the user for a test hostname and run `mise run test:route53` with their OK; verify it passes and leaves no test records behind
- [x] 4.4 Run `mise run fmt`, `go vet ./...`, `mise run test`, the race tests, `mise run test:tags` and `openspec validate add-route53-provider --strict`; verify all pass

## Workflow follow-up

- Archive the change after review.
- Remaining follow-ups: packaging (image, Home Assistant add-on, Kubernetes manifests, GoReleaser), CI and release flow.
