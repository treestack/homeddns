# Design

## Context

Unlike Route53, Cloudflare has no record sets: each address is its own record with an ID, and several records may share a name and type. Records can be proxied (orange cloud), which forces an automatic TTL. The API offers a batch endpoint (`POST /zones/{zone_id}/dns_records/batch`) that applies deletes, patches, puts and posts in one database transaction: if one fails, nothing is applied.

## Decisions

**HTTP client from the standard library.** The provider needs five calls (list zones, list records, batch, delete via batch). An SDK would add a large dependency tree for little gain; a small client with `net/http` and `encoding/json` keeps the binary small and the code readable.

**Upsert as delete-and-create in one batch.** When anything differs, all existing records of the name and type are deleted and one new record is created, in one batch. Alternatives: patch the first record and delete the others. Delete-and-create gives every change a new record ID, so a later delete of an old ID fails instead of deleting a newer value. That keeps the guarantee from the Route53 review (a stale-record cleanup never removes a newer update). Proxy setting, comment and tags of the first existing record are copied to the new one.

**Delete by ID in a batch.** A delete reads the records of the name and type, picks the one holding the value and deletes it by ID. If it was replaced meanwhile, the ID no longer exists and the batch fails; the error is reported, not "not found", because the record did hold the value when it was read.

**Unchanged check.** An upsert sends nothing when exactly one record exists with the requested value and either the configured TTL or the proxy turned on (proxied records always have an automatic TTL, so their TTL cannot match).

**Zone discovery like Route53.** With `CLOUDFLARE_ZONE_ID`, every call uses that zone. Otherwise the provider asks for zones named after the hostname and each parent domain, longest first, and takes the first active one; results are cached per hostname, failures are not. The core's zone hint is not used, to keep behaviour identical to Route53.

**TTL.** Records get `DNS_TTL`. Cloudflare accepts 60 to 86400 (30 on Enterprise); other values are reported as API errors. Proxied records are written with TTL 1 (automatic).

**Errors.** Cloudflare's error codes and messages are included in returned errors together with the operation and hostname. The token is only ever sent in the `Authorization` header and never logged or included in errors.

## Risks

- Not tested against the real API by the maintainers. The fake API follows the documentation; a live test (`mise run test:cloudflare`) exists for anyone with a zone.
- A non-proxied record that a user wants proxied must be switched in the Cloudflare dashboard; HomeDDNS keeps that setting from then on.
