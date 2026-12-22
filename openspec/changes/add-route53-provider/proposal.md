# Proposal

## Why

HomeDDNS currently supports only netcup. Many home-lab users keep their domains in AWS Route53, and Route53 is the provider the maintainers can test against a real account. Adding it also proves that the plugin system works for a second provider without changes to the core.

## What Changes

- New provider `aws_route53` (alias `route53`, already accepted by the registry) that manages A/AAAA records in Route53 public hosted zones.
- Credentials through the standard AWS credential chain (environment, shared config, IRSA/web identity, instance or container roles). `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN` and `AWS_REGION` from the settings lookup take precedence, so the Home Assistant options file works too.
- Hosted zone discovery per hostname (longest matching public zone, cached), or a fixed zone via the new setting `ROUTE53_ZONE_ID`.
- Records are written with the configured TTL. Updating a multi-value record set replaces it with the single new address. Deleting a stale record removes only the matching value.
- Single-provider build tag `aws_route53`.
- An opt-in live check (`mise run test:route53`) against a real hosted zone, using a throwaway test hostname.
- README: Route53 settings, the IAM permissions needed with and without zone discovery, and IRSA usage.

## Capabilities

### New Capabilities
- `provider-route53`: DNS record management in AWS Route53 hosted zones.

### Modified Capabilities

None. The provider contract, registry, alias and default-provider rules in `provider-plugin-system` already cover a second provider.

## Impact

- New code: `internal/provider/route53/`, `provider_route53.go` (package `main`), tests, a mise task and README sections.
- New dependency: the AWS SDK for Go v2 (`config`, `credentials`, `service/route53`). Single-provider netcup builds do not include it.
- External systems: AWS Route53 API (`ListHostedZones`, `ListResourceRecordSets`, `ChangeResourceRecordSets`) and the AWS credential sources.
- The default provider stays `netcup_ccp`. Route53 users set `DNS_PROVIDER=aws_route53` or use a Route53-only build.
