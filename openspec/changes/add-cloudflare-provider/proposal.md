# Proposal

## Why

HomeDDNS only helps people whose domain is at netcup or in AWS Route53. Cloudflare is the most widely used DNS host for private domains, so supporting it is the biggest step to make HomeDDNS useful for more people.

## What Changes

- New provider `cloudflare` using the Cloudflare API v4 with an API token (`CLOUDFLARE_API_TOKEN`).
- Optional `CLOUDFLARE_ZONE_ID` fixes the zone; without it the zone is found by name, which needs the token's Zone Read permission.
- Updates replace all records of the name and type with one record in a single atomic batch; deletes only remove the record holding the given value and fail if it was replaced in the meantime, like Route53.
- Existing records keep their proxy setting, comment and tags; new records are created without the proxy.
- The add-on offers `cloudflare` and the two new options; the README gets a Cloudflare setup section; a live test (`mise run test:cloudflare`) for people with a Cloudflare zone.

## Capabilities

### New Capabilities
- `provider-cloudflare`: the Cloudflare provider.

### Modified Capabilities
- `home-assistant-addon`: "Options" offers `cloudflare`; "Secret options hidden" covers the API token.
- `release-artifacts`: "Container image" lists `cloudflare` among the providers.

## Impact

- New package `internal/provider/cloudflare` (standard library only: `net/http`, `encoding/json`), blank import in `main.go`.
- Add-on `config.yaml` and translations, README, `mise.toml` task.
- Not tested against the real API by the maintainers so far; the fake API in the tests follows the documented behaviour.
