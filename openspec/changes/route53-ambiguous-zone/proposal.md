# Proposal

## Why

Route53 allows several public hosted zones with the same name — a
forgotten old zone next to the delegated one is the usual way to get
there. Zone discovery keeps the longest matching name and, between two
zones of that name, simply the first one the listing returns. If that is
the zone the registrar does not delegate, every update succeeds, the
router gets `good`, `/status` looks healthy and the hostname still does
not resolve. Nothing anywhere reports a problem. Issue #40.

## What Changes

- Discovery refuses to guess: several public hosted zones with the
  longest matching name fail the operation with an error that names the
  hostname, the zone name, the zone IDs found and `ROUTE53_ZONE_ID` as
  the way out.
- The failure is classified `zone_not_found`, like "no public zone for
  this hostname": both mean HomeDDNS could not settle on a zone, and the
  status page points the user at their zone setup.
- Setting `ROUTE53_ZONE_ID` skips discovery and is unaffected, as is a
  private zone of the same name, which is still ignored.

## Capabilities

### Modified Capabilities

- `provider-route53`: "Hosted zone discovery" gains the rule for several
  zones of one name; "Classified failures" names that case as
  `zone_not_found`.

## Impact

- `internal/provider/route53/route53.go`: `zoneFor` collects the IDs of
  the best-matching name instead of keeping the first.
- `internal/provider/route53/zones_test.go`: a test for two public zones
  of one name and for the private-duplicate case staying fine.
- `docs/providers.md`, `docs/troubleshooting.md`: what the error means
  and that `ROUTE53_ZONE_ID` settles it.
- `CHANGELOG.md`: an entry under `Unreleased` → `Fixed`.
