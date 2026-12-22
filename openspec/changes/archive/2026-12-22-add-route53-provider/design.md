# Design

## Context

The provider contract, registry and build-tag scheme exist (see `openspec/specs/provider-plugin-system`). netcup is the only provider so far. Route53 is a different kind of provider: it discovers zones on its own and needs AWS request signing and credential sources (static keys, shared config, IRSA, instance roles), which are hard to get right by hand.

## Goals / Non-Goals

**Goals:**
- A Route53 provider that passes the shared contract test and works with IRSA in Kubernetes.
- A netcup-only build that doesn't pull in the AWS SDK.
- A live check against a real hosted zone that only runs on purpose.

**Non-Goals:**
- Private hosted zones, alias records, routing policies (weighted, latency, geo) and health checks.
- Waiting for changes to reach `INSYNC`. DynDNS clients only need the change to be accepted.
- Changes to the core or the provider contract.

## Decisions

### AWS SDK for Go v2
The provider uses `aws-sdk-go-v2` (`config.LoadDefaultConfig`, `service/route53`). *Alternative:* hand-written SigV4 requests against the Route53 REST/XML API. That would avoid a large dependency, but would mean re-implementing the credential chain (IRSA web identity, IMDS, SSO, shared config). Rejected, because getting credentials wrong is worse than a bigger binary. The build tags keep the SDK out of netcup-only builds.

Static keys from the settings lookup are passed with `config.WithCredentialsProvider` and `AWS_REGION` with `config.WithRegion`. Everything else comes from the SDK's default chain. The provider does not read the process environment itself, though the SDK does for its own chain.

### Narrow API interface for tests
The provider depends on a small interface with the three SDK methods it uses (`ListHostedZones`, `ListResourceRecordSets`, `ChangeResourceRecordSets`). Tests use an in-memory fake that implements those methods over a map of zones and record sets. It covers pagination, private zones, `\052` escaping, and the "start at name/type" semantics of `ListResourceRecordSets` (it returns the next set in order, which may be a neighbour). *Alternative:* an `httptest` server speaking Route53 XML. Rejected as too much code for what the SDK already guarantees.

### Zone discovery and cache
`ListHostedZones` is paged through completely. The longest public zone that equals the hostname or is a suffix at a label boundary wins. Hits are cached in a `map[hostname]zoneID` behind a mutex; misses are not cached. With `ROUTE53_ZONE_ID` (prefix `/hostedzone/` stripped) no listing happens. The core's zone hint is ignored, because Route53 knows the real zone boundaries.

### Record sets
- **Read:** `ListResourceRecordSets` with `StartRecordName`/`StartRecordType` and `MaxItems=1`. The result is accepted only if its name (with `\052` → `*`, case-insensitive, trailing dot ignored) and type match exactly.
- **Upsert:** read first. If the set holds exactly the one requested value with the requested TTL, nothing is sent; otherwise one `UPSERT` with a single value and the TTL is sent.
- **Delete:** read first. If the value is the only one, send a `DELETE` carrying the set exactly as read, which Route53 requires. If other values remain, send an `UPSERT` with them and the set's TTL. If the value is absent, return `ErrNotFound`.

`Get` returns the first value. If stale-record cleanup ever meets a multi-value set, it removes one value per update. That's acceptable for a case DynDNS never creates itself.

### Build tags
`provider_route53.go` (package `main`) uses `//go:build !single_provider || aws_route53`. `mise run test:tags` gets the variant `single_provider,aws_route53`, and its provider test checks that only `aws_route53` is present.

### Live check
`mise run test:route53` runs a Go test behind the build tag `live` and the variable `ROUTE53_TEST_HOSTNAME`. It uses the normal AWS chain. On the test hostname it creates an A record, upserts it again (expecting unchanged), changes it, adds and removes an AAAA record via conditional delete, and finally deletes everything it created. It never runs in `mise run test` or CI.

## Risks / Trade-offs

- [The SDK adds several MB to default and Route53 builds] → Single-provider netcup builds exclude it. Binary size is documented, not optimised further.
- [The read-then-write upsert can race with another writer] → Route53 applies change batches atomically, and DynDNS has a single writer per name. The next update corrects any interleaving.
- [Zones are cached forever per hostname; a deleted or recreated zone keeps its old ID until restart] → The error is logged with the hostname, and a restart clears the cache. `ROUTE53_ZONE_ID` avoids discovery completely.
- [The live check writes to a real zone] → It needs an explicit test hostname, only touches that name, and cleans up even when a step fails.

## Migration Plan

Additive. Existing netcup setups are unaffected; Route53 users set `DNS_PROVIDER=aws_route53` plus AWS credentials.
